package player

import (
	"testing"

	"efireostreamer/internal/media"
)

func newRequestTestEngine(t *testing.T) *Engine {
	t.Helper()
	eng := NewEngine(Config{
		Mode: ModeMedia,
		Tracks: []media.Track{
			{ID: 0, Title: "Track 0", Kind: media.KindAudio, Duration: 100},
			{ID: 1, Title: "Track 1", Kind: media.KindAudio, Duration: 100},
			{ID: 2, Title: "Track 2", Kind: media.KindAudio, Duration: 100},
		},
		AutoPlay: true,
	})
	t.Cleanup(eng.Close)
	return eng
}

func TestRequestLikesDislikesAndSorting(t *testing.T) {
	eng := newRequestTestEngine(t)
	// Register 5 viewers so negative auto-delete threshold is ceil(0.6*5) = 3.
	for _, id := range []string{"v1", "v2", "v3", "v4", "v5"} {
		eng.RegisterViewer(id, "10.0.0.1", "test", id)
	}

	eng.CastRequestVote("v1", 1, 1)
	eng.CastRequestVote("v2", 1, 1)
	eng.CastRequestVote("v1", 2, 1)
	eng.CastRequestVote("v2", 2, -1)

	reqs := eng.ListRequests()
	if len(reqs) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(reqs))
	}
	if reqs[0].TrackID != 1 || reqs[0].Score != 2 || reqs[0].Likes != 2 || reqs[0].Dislikes != 0 {
		t.Fatalf("unexpected top request: %+v", reqs[0])
	}
	if reqs[1].TrackID != 2 || reqs[1].Score != 0 || reqs[1].Likes != 1 || reqs[1].Dislikes != 1 {
		t.Fatalf("unexpected second request: %+v", reqs[1])
	}

	// ClientVotes reflects caller's votes.
	v2 := eng.ClientVotes("v2")
	if v2[1] != 1 || v2[2] != -1 {
		t.Fatalf("unexpected v2 votes: %+v", v2)
	}

	// Toggle same vote removes it.
	eng.CastRequestVote("v1", 1, 1)
	reqs = eng.ListRequests()
	if reqs[0].TrackID != 1 || reqs[0].Score != 1 {
		t.Fatalf("expected score 1 after toggle, got %+v", reqs[0])
	}
}

func TestRequestAutoDeleteAtMinus60Percent(t *testing.T) {
	eng := newRequestTestEngine(t)
	// 5 viewers -> threshold is -ceil(0.6*5) = -3.
	for _, id := range []string{"v1", "v2", "v3", "v4", "v5"} {
		eng.RegisterViewer(id, "10.0.0.1", "test", id)
	}

	eng.CastRequestVote("v1", 2, -1)
	eng.CastRequestVote("v2", 2, -1)
	if len(eng.ListRequests()) != 1 {
		t.Fatalf("expected request to survive at score -2 (threshold -3)")
	}
	eng.CastRequestVote("v3", 2, -1)
	if len(eng.ListRequests()) != 0 {
		t.Fatalf("expected request to be auto-deleted at score -3")
	}
}

func TestEnqueueRequestNext(t *testing.T) {
	eng := newRequestTestEngine(t)
	eng.CastRequestVote("v1", 2, 1)

	snap := eng.EnqueueRequestNext(2)
	if len(snap.Requests) != 0 {
		t.Fatalf("expected request removed after enqueue, got %+v", snap.Requests)
	}
	if len(snap.Queue) != 3 || snap.Queue[1].ID != 2 {
		t.Fatalf("expected track 2 immediately after current track 0, got queue=%+v", snap.Queue)
	}
}

func TestRequestSignedNegativeScore(t *testing.T) {
	// With 0 viewers (e.g. host on /control), a dislike must keep score = -1 instead of deleting immediately.
	eng := newRequestTestEngine(t)
	eng.CastRequestVote("host", 1, -1)
	reqs := eng.ListRequests()
	if len(reqs) != 1 || reqs[0].TrackID != 1 || reqs[0].Score != -1 || reqs[0].Dislikes != 1 {
		t.Fatalf("expected signed score -1 with 0 viewers, got %+v", reqs)
	}

	// With 1 viewer, a dislike must also keep score = -1.
	eng.RegisterViewer("v1", "10.0.0.1", "test", "v1")
	eng.CastRequestVote("v1", 2, -1)
	reqs = eng.ListRequests()
	found := false
	for _, r := range reqs {
		if r.TrackID == 2 && r.Score == -1 && r.Dislikes == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected track 2 with signed score -1 for 1 viewer, got %+v", reqs)
	}
}
