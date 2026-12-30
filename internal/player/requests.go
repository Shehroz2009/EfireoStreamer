package player

import (
	"math"
	"sort"
	"strings"
	"time"

	"lanstream/internal/media"
)

// RequestInfo describes a viewer request (with likes/dislikes) for a specific track.
type RequestInfo struct {
	TrackID     int    `json:"trackId"`
	Title       string `json:"title"`
	Artist      string `json:"artist,omitempty"`
	Score       int    `json:"score"`
	Likes       int    `json:"likes"`
	Dislikes    int    `json:"dislikes"`
	Votes       int    `json:"votes"` // alias of Score for backwards compatibility
	RequestedBy string `json:"requestedBy,omitempty"`
	UpdatedAtMs int64  `json:"updatedAtMs"`
}

type requestRecord struct {
	trackID     int
	votes       map[string]int // +1 = like, -1 = dislike
	requestedBy string
	firstAt     time.Time
	updatedAt   time.Time
}

// maxTrackedRequests caps how many distinct track requests are kept in memory.
const maxTrackedRequests = 256

// CastRequestVote records, updates, or toggles a viewer's vote (+1 like, -1 dislike, 0 remove).
// Clicking the same vote again removes it.
// If score drops to or below -(ceil(0.6 * activeViewers)) with at least one dislike,
// the request is automatically deleted.
func (e *Engine) CastRequestVote(clientID string, trackID int, vote int) (Snapshot, bool) {
	clientID = strings.TrimSpace(clientID)
	if vote > 0 {
		vote = 1
	} else if vote < 0 {
		vote = -1
	} else {
		vote = 0
	}

	e.mu.Lock()
	now := time.Now()
	if e.requests == nil {
		e.requests = make(map[int]*requestRecord)
	}
	rec, exists := e.requests[trackID]
	if !exists {
		if vote == 0 {
			e.mu.Unlock()
			return e.snapshotLocked(now), true
		}
		if _, ok := e.findTrackLocked(trackID); !ok {
			e.mu.Unlock()
			return e.snapshotLocked(now), false
		}
		if len(e.requests) >= maxTrackedRequests {
			e.mu.Unlock()
			return e.snapshotLocked(now), false
		}
		rec = &requestRecord{
			trackID:     trackID,
			votes:       make(map[string]int),
			requestedBy: clientID,
			firstAt:     now,
			updatedAt:   now,
		}
		e.requests[trackID] = rec
	}

	if vote == 0 || rec.votes[clientID] == vote {
		delete(rec.votes, clientID)
	} else {
		rec.votes[clientID] = vote
		if rec.requestedBy == "" {
			rec.requestedBy = clientID
		}
	}
	rec.updatedAt = now

	if len(rec.votes) == 0 {
		delete(e.requests, trackID)
	} else {
		likes, dislikes := countVoteMap(rec.votes)
		score := likes - dislikes
		activeViewers := e.viewers
		if activeViewers < 1 {
			activeViewers = 1
		}
		negThreshold := int(math.Ceil(0.6 * float64(activeViewers)))
		if dislikes > 0 && score <= -negThreshold {
			delete(e.requests, trackID)
		}
	}

	e.version++
	snap := e.snapshotLocked(now)
	e.mu.Unlock()
	e.broadcast(snap)
	return snap, true
}

// ToggleRequestVote toggles a +1 (like) vote for backwards compatibility.
func (e *Engine) ToggleRequestVote(clientID string, trackID int) (Snapshot, bool) {
	return e.CastRequestVote(clientID, trackID, 1)
}

// ClientVotes returns the caller's current vote (+1/-1) per trackID.
func (e *Engine) ClientVotes(clientID string) map[int]int {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make(map[int]int)
	for trackID, rec := range e.requests {
		if v, ok := rec.votes[clientID]; ok && v != 0 {
			out[trackID] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// EnqueueRequestNext moves/inserts the requested track right after the current track
// in the playback queue and removes it from the requests list.
func (e *Engine) EnqueueRequestNext(trackID int) Snapshot {
	e.mu.Lock()
	now := time.Now()
	if e.requests != nil {
		delete(e.requests, trackID)
	}

	trackIdx := -1
	for i, t := range e.tracks {
		if t.ID == trackID {
			trackIdx = i
			break
		}
	}
	if trackIdx >= 0 && len(e.order) > 0 {
		foundPos := -1
		for i, idx := range e.order {
			if idx == trackIdx {
				foundPos = i
				break
			}
		}
		if foundPos == e.cursor {
			// Already playing; nothing to move.
		} else if foundPos >= 0 {
			// Remove from existing slot and insert immediately after cursor.
			e.order = append(e.order[:foundPos], e.order[foundPos+1:]...)
			if foundPos < e.cursor {
				e.cursor--
			}
			insertPos := e.cursor + 1
			if insertPos > len(e.order) {
				insertPos = len(e.order)
			}
			e.order = append(e.order, 0)
			copy(e.order[insertPos+1:], e.order[insertPos:])
			e.order[insertPos] = trackIdx
		} else {
			insertPos := e.cursor + 1
			if insertPos > len(e.order) {
				insertPos = len(e.order)
			}
			e.order = append(e.order, 0)
			copy(e.order[insertPos+1:], e.order[insertPos:])
			e.order[insertPos] = trackIdx
		}
	}

	e.version++
	snap := e.snapshotLocked(now)
	e.mu.Unlock()
	e.broadcast(snap)
	return snap
}

// ClearRequest removes a single track request (reject/delete).
func (e *Engine) ClearRequest(trackID int) Snapshot {
	e.mu.Lock()
	now := time.Now()
	if e.requests != nil {
		delete(e.requests, trackID)
	}
	e.version++
	snap := e.snapshotLocked(now)
	e.mu.Unlock()
	e.broadcast(snap)
	return snap
}

// ClearAllRequests removes every track request.
func (e *Engine) ClearAllRequests() Snapshot {
	e.mu.Lock()
	now := time.Now()
	e.requests = make(map[int]*requestRecord)
	e.version++
	snap := e.snapshotLocked(now)
	e.mu.Unlock()
	e.broadcast(snap)
	return snap
}

// ApproveRequest plays the requested track immediately and removes its request.
func (e *Engine) ApproveRequest(trackID int) Snapshot {
	e.SelectTrack(trackID)
	return e.ClearRequest(trackID)
}

// ListRequests returns tracked requests sorted by score (desc), likes (desc), age (asc).
func (e *Engine) ListRequests() []RequestInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.listRequestsLocked()
}

func (e *Engine) listRequestsLocked() []RequestInfo {
	if len(e.requests) == 0 {
		return nil
	}
	out := make([]RequestInfo, 0, len(e.requests))
	for _, rec := range e.requests {
		title, artist := "", ""
		if t, ok := e.findTrackLocked(rec.trackID); ok {
			title = t.Title
			artist = t.Artist
		}
		likes, dislikes := countVoteMap(rec.votes)
		score := likes - dislikes
		out = append(out, RequestInfo{
			TrackID:     rec.trackID,
			Title:       title,
			Artist:      artist,
			Score:       score,
			Likes:       likes,
			Dislikes:    dislikes,
			Votes:       score,
			RequestedBy: rec.requestedBy,
			UpdatedAtMs: rec.updatedAt.UnixMilli(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].Likes != out[j].Likes {
			return out[i].Likes > out[j].Likes
		}
		if out[i].UpdatedAtMs != out[j].UpdatedAtMs {
			return out[i].UpdatedAtMs < out[j].UpdatedAtMs
		}
		return out[i].TrackID < out[j].TrackID
	})
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}

func countVoteMap(votes map[string]int) (likes, dislikes int) {
	for _, v := range votes {
		if v > 0 {
			likes++
		} else if v < 0 {
			dislikes++
		}
	}
	return likes, dislikes
}

func (e *Engine) findTrackLocked(trackID int) (media.Track, bool) {
	for _, t := range e.tracks {
		if t.ID == trackID {
			return t, true
		}
	}
	return media.Track{}, false
}
