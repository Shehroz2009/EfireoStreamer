package server

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
)

const (
	transcodeIdleGrace     = 5 * time.Second
	transcodeJoinTolerance = 0.05     // seconds (tight tolerance prevents ~1s sync offsets)
	transcodeMaxBuffered   = 48 << 20 // bytes retained per session
	transcodeReadChunkSize = 64 * 1024
	liveEdgeBackBytes      = 8192 // start late-joining live audio near live edge
)

type transcodeKey struct {
	trackID int
	quality player.Quality
}

func canJoin(sessionStart, reqStart float64) bool {
	return math.Abs(sessionStart-reqStart) <= transcodeJoinTolerance
}

// transcodeHub manages shared FFmpeg transcode sessions ("shared growing file").
// Clients requesting the same (trackID, quality) within transcodeJoinTolerance
// share one full-speed FFmpeg process and each receive the complete byte stream
// from byte 0 so browser buffering and seek offsets match a private FFmpeg.
type transcodeHub struct {
	mu       sync.Mutex
	sessions map[transcodeKey][]*sharedTranscode
	closed   bool
}

func newTranscodeHub() *transcodeHub {
	return &transcodeHub{
		sessions: make(map[transcodeKey][]*sharedTranscode),
	}
}

// Close terminates all active FFmpeg transcode sessions.
func (h *transcodeHub) Close() {
	h.mu.Lock()
	h.closed = true
	var list []*sharedTranscode
	for k, group := range h.sessions {
		list = append(list, group...)
		delete(h.sessions, k)
	}
	h.mu.Unlock()

	for _, s := range list {
		s.stop()
	}
}

// Serve streams a shared transcoded track for (track.ID, quality) to the HTTP response.
func (h *transcodeHub) Serve(w http.ResponseWriter, r *http.Request, track media.Track, startSec float64, quality player.Quality) error {
	return h.ServeWithEncoder(w, r, track, startSec, quality, "libx264")
}

// ServeWithEncoder streams a shared transcoded track using the specified video encoder.
func (h *transcodeHub) ServeWithEncoder(w http.ResponseWriter, r *http.Request, track media.Track, startSec float64, quality player.Quality, videoEncoder string) error {
	args, contentType := buildTranscodeArgsForEncoder(track, startSec, quality, videoEncoder)
	key := transcodeKey{trackID: track.ID, quality: quality}

	isLiveAudio := track.IsLive && contentType == "audio/mpeg"
	session, rd, err := h.acquire(key, startSec, track.IsLive, isLiveAudio, args)
	if err != nil {
		return err
	}
	defer func() {
		session.detach(rd)
		h.releaseIfIdle(key, session)
	}()

	ctx := r.Context()
	stopWake := context.AfterFunc(ctx, func() {
		session.mu.Lock()
		session.cond.Broadcast()
		session.mu.Unlock()
	})
	defer stopWake()

	buf := make([]byte, transcodeReadChunkSize)
	// Wait for the first byte before sending 200 OK so callers can fall back
	// (e.g. to proxyRemoteStream) if FFmpeg fails with zero output.
	firstN, firstErr := session.read(ctx, rd, buf)
	if firstN == 0 {
		if ctx.Err() != nil {
			return nil
		}
		if firstErr != nil && !errors.Is(firstErr, io.EOF) {
			return firstErr
		}
		return errors.New("transcode produced no output")
	}

	flusher, _ := w.(http.Flusher)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusOK)

	if _, werr := w.Write(buf[:firstN]); werr != nil {
		return nil
	}
	if flusher != nil {
		flusher.Flush()
	}
	if firstErr != nil {
		return nil
	}

	for {
		n, err := session.read(ctx, rd, buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return nil
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if err != nil {
			return nil
		}
	}
}

func (h *transcodeHub) acquire(key transcodeKey, startSec float64, isLive, isLiveAudio bool, args []string) (*sharedTranscode, *transcodeReader, error) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil, nil, errors.New("transcode hub closed")
	}

	for _, existing := range h.sessions[key] {
		if canJoin(existing.startSec, startSec) {
			if rd := existing.attach(); rd != nil {
				h.mu.Unlock()
				return existing, rd, nil
			}
		}
	}

	session := newSharedTranscode(startSec, isLive, isLiveAudio)
	if err := session.start(args); err != nil {
		h.mu.Unlock()
		return nil, nil, err
	}
	rd := session.attach()
	h.sessions[key] = append(h.sessions[key], session)
	h.mu.Unlock()
	return session, rd, nil
}

func (h *transcodeHub) releaseIfIdle(key transcodeKey, s *sharedTranscode) {
	if s.readerCount() > 0 {
		return
	}
	s.scheduleIdleStop(transcodeIdleGrace, func() {
		h.mu.Lock()
		// Re-check under h.mu -> s.mu lock ordering to avoid racing with acquire().
		s.mu.Lock()
		if s.stopped || len(s.readers) > 0 {
			s.mu.Unlock()
			h.mu.Unlock()
			return
		}
		s.stopped = true
		cancel := s.cancel
		s.data = nil
		if s.idleTimer != nil {
			s.idleTimer.Stop()
			s.idleTimer = nil
		}
		s.cond.Broadcast()
		s.mu.Unlock()

		group := h.sessions[key]
		for i, cur := range group {
			if cur == s {
				group = append(group[:i], group[i+1:]...)
				break
			}
		}
		if len(group) == 0 {
			delete(h.sessions, key)
		} else {
			h.sessions[key] = group
		}
		h.mu.Unlock()

		if cancel != nil {
			cancel()
		}
	})
}

type transcodeReader struct {
	pos int64
}

type sharedTranscode struct {
	startSec    float64
	isLive      bool
	isLiveAudio bool
	maxBuffered int

	mu        sync.Mutex
	cond      *sync.Cond
	data      []byte
	base      int64
	total     int64
	joinable  bool
	done      bool
	stopped   bool
	readers   map[*transcodeReader]struct{}
	cancel    context.CancelFunc
	idleTimer *time.Timer
}

func newSharedTranscode(startSec float64, isLive, isLiveAudio bool) *sharedTranscode {
	s := &sharedTranscode{
		startSec:    startSec,
		isLive:      isLive,
		isLiveAudio: isLiveAudio,
		maxBuffered: transcodeMaxBuffered,
		joinable:    true,
		readers:     make(map[*transcodeReader]struct{}),
	}
	s.cond = sync.NewCond(&s.mu)
	return s
}

func (s *sharedTranscode) start(args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	cmd.Stderr = io.Discard
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}

	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()

	go func() {
		s.pump(stdout)
		_ = stdout.Close()
		_ = cmd.Wait()
	}()
	return nil
}

func (s *sharedTranscode) pump(r io.Reader) {
	buf := make([]byte, transcodeReadChunkSize)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			s.mu.Lock()
			for !s.stopped && len(s.data) >= s.maxBuffered && !s.trimLocked() {
				s.cond.Wait()
			}
			if s.stopped {
				s.mu.Unlock()
				return
			}
			s.data = append(s.data, buf[:n]...)
			s.total += int64(n)
			s.cond.Broadcast()
			s.mu.Unlock()
		}
		if err != nil {
			s.mu.Lock()
			s.done = true
			s.cond.Broadcast()
			s.mu.Unlock()
			return
		}
	}
}

func (s *sharedTranscode) trimLocked() bool {
	if len(s.readers) == 0 {
		return false
	}
	minPos := s.total
	for rd := range s.readers {
		if rd.pos < minPos {
			minPos = rd.pos
		}
	}
	if minPos <= s.base {
		return false
	}
	drop := int(minPos - s.base)
	rem := len(s.data) - drop
	if rem <= 0 {
		s.data = nil
	} else {
		next := make([]byte, rem)
		copy(next, s.data[drop:])
		s.data = next
	}
	s.base = minPos
	s.joinable = false
	return true
}

func (s *sharedTranscode) attach() *transcodeReader {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.attachLocked()
}

func (s *sharedTranscode) attachLocked() *transcodeReader {
	if s.stopped || !s.joinable || (s.done && s.total == 0) || (s.isLive && s.done) {
		return nil
	}
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}
	startPos := int64(0)
	if s.isLiveAudio && s.total > 0 {
		startPos = s.total - liveEdgeBackBytes
		if startPos < s.base {
			startPos = s.base
		}
	}
	rd := &transcodeReader{pos: startPos}
	s.readers[rd] = struct{}{}
	return rd
}

func (s *sharedTranscode) detach(rd *transcodeReader) {
	if rd == nil {
		return
	}
	s.mu.Lock()
	delete(s.readers, rd)
	s.cond.Broadcast()
	s.mu.Unlock()
}

func (s *sharedTranscode) read(ctx context.Context, rd *transcodeReader, buf []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for rd.pos >= s.total && !s.done && !s.stopped && ctx.Err() == nil {
		s.cond.Wait()
	}
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	if s.stopped {
		return 0, io.EOF
	}
	if rd.pos < s.total {
		offset := rd.pos - s.base
		if offset < 0 {
			return 0, io.EOF
		}
		n := copy(buf, s.data[offset:])
		rd.pos += int64(n)
		s.cond.Broadcast()
		return n, nil
	}
	return 0, io.EOF
}

func (s *sharedTranscode) readerCount() int {
	s.mu.Lock()
	n := len(s.readers)
	s.mu.Unlock()
	return n
}

func (s *sharedTranscode) scheduleIdleStop(delay time.Duration, onIdle func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || len(s.readers) > 0 {
		return
	}
	if s.idleTimer != nil {
		s.idleTimer.Stop()
	}
	s.idleTimer = time.AfterFunc(delay, onIdle)
}

func (s *sharedTranscode) stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	cancel := s.cancel
	s.data = nil
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}
	s.cond.Broadcast()
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
}
