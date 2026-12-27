package server

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"lanstream/internal/media"
	"lanstream/internal/player"
)

const (
	transcodeIdleGrace   = 5 * time.Second
	transcodeSeekWindow  = 4.0
	transcodeInitTimeout = 8 * time.Second
	transcodeClientBuf   = 64
	transcodeMaxInitSize = 4 * 1024 * 1024 // 4 MiB safety cap
	transcodeMaxFragSize = 8 * 1024 * 1024 // 8 MiB safety cap
)

type transcodeKey struct {
	trackID int
	quality player.Quality
}

// transcodeHub manages at most one FFmpeg transcoder per (trackID, quality)
// and fans out its output to all viewers watching that quality preset.
type transcodeHub struct {
	mu       sync.Mutex
	sessions map[transcodeKey]*sharedTranscode
	closed   bool
}

func newTranscodeHub() *transcodeHub {
	return &transcodeHub{
		sessions: make(map[transcodeKey]*sharedTranscode),
	}
}

// Close terminates all active FFmpeg transcode sessions.
func (h *transcodeHub) Close() {
	h.mu.Lock()
	h.closed = true
	list := make([]*sharedTranscode, 0, len(h.sessions))
	for k, s := range h.sessions {
		list = append(list, s)
		delete(h.sessions, k)
	}
	h.mu.Unlock()

	for _, s := range list {
		s.stop()
	}
}

// Serve streams a shared transcoded track for (track.ID, quality) to the HTTP response.
func (h *transcodeHub) Serve(w http.ResponseWriter, r *http.Request, track media.Track, startSec float64, quality player.Quality) error {
	args, contentType := buildTranscodeArgs(track, startSec, quality)
	// Insert -re right before -i so a single shared FFmpeg process paces at real-time speed.
	args = insertRealTimeFlag(args)

	session, err := h.acquire(track.ID, quality, startSec, contentType, args)
	if err != nil {
		return err
	}

	sub, initSeg, lastFrag, err := session.subscribe(r.Context())
	if err != nil {
		h.releaseIfIdle(track.ID, quality, session)
		return err
	}
	defer func() {
		session.unsubscribe(sub)
		h.releaseIfIdle(track.ID, quality, session)
	}()

	flusher, _ := w.(http.Flusher)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	if len(initSeg) > 0 {
		if _, err := w.Write(initSeg); err != nil {
			return nil
		}
	}
	if len(lastFrag) > 0 {
		if _, err := w.Write(lastFrag); err != nil {
			return nil
		}
	}
	if flusher != nil {
		flusher.Flush()
	}

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case chunk, ok := <-sub:
			if !ok {
				return nil
			}
			if _, err := w.Write(chunk); err != nil {
				return nil
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}

func (h *transcodeHub) acquire(trackID int, quality player.Quality, startSec float64, contentType string, args []string) (*sharedTranscode, error) {
	key := transcodeKey{trackID: trackID, quality: quality}

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil, errors.New("transcode hub closed")
	}

	var stale *sharedTranscode
	if existing, ok := h.sessions[key]; ok {
		if existing.isReusable(startSec) {
			existing.cancelIdleStop()
			h.mu.Unlock()
			return existing, nil
		}
		stale = existing
		delete(h.sessions, key)
	}

	isMP4 := contentType == "video/mp4"
	session := newSharedTranscode(startSec, isMP4, func(s *sharedTranscode) {
		h.mu.Lock()
		if h.sessions[key] == s {
			delete(h.sessions, key)
		}
		h.mu.Unlock()
	})
	h.sessions[key] = session
	h.mu.Unlock()

	if stale != nil {
		stale.stop()
	}

	if err := session.start(args); err != nil {
		h.mu.Lock()
		if h.sessions[key] == session {
			delete(h.sessions, key)
		}
		h.mu.Unlock()
		return nil, err
	}

	return session, nil
}

func (h *transcodeHub) releaseIfIdle(trackID int, quality player.Quality, s *sharedTranscode) {
	if s.clientCount() > 0 {
		return
	}
	s.scheduleIdleStop(transcodeIdleGrace, func() {
		h.mu.Lock()
		key := transcodeKey{trackID: trackID, quality: quality}
		if h.sessions[key] == s {
			delete(h.sessions, key)
		}
		h.mu.Unlock()
	})
}

func insertRealTimeFlag(args []string) []string {
	out := make([]string, 0, len(args)+1)
	inserted := false
	for _, a := range args {
		if !inserted && a == "-i" {
			out = append(out, "-re")
			inserted = true
		}
		out = append(out, a)
	}
	return out
}

type sharedTranscode struct {
	startSec  float64
	startedAt time.Time
	isMP4     bool
	onDone    func(*sharedTranscode)

	mu           sync.RWMutex
	clients      map[chan []byte]struct{}
	initSeg      []byte
	lastFragment []byte
	initReady    bool
	initReadyCh  chan struct{}
	initClosed   bool
	stopped      bool
	idleTimer    *time.Timer
	cancel       context.CancelFunc
	doneCh       chan struct{}
}

func newSharedTranscode(startSec float64, isMP4 bool, onDone func(*sharedTranscode)) *sharedTranscode {
	s := &sharedTranscode{
		startSec:    startSec,
		startedAt:   time.Now(),
		isMP4:       isMP4,
		onDone:      onDone,
		clients:     make(map[chan []byte]struct{}),
		initReadyCh: make(chan struct{}),
		doneCh:      make(chan struct{}),
	}
	if !isMP4 {
		s.initReady = true
		s.initClosed = true
		close(s.initReadyCh)
	}
	return s
}

func (s *sharedTranscode) isReusable(reqStart float64) bool {
	s.mu.RLock()
	stopped := s.stopped
	elapsed := time.Since(s.startedAt).Seconds()
	s.mu.RUnlock()
	if stopped {
		return false
	}
	// Avoid tearing down an already running encoder when a client joins near the live position.
	estPos := s.startSec + elapsed
	return math.Abs(estPos-reqStart) <= transcodeSeekWindow
}

func (s *sharedTranscode) start(args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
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

	go s.readLoop(stdout, cmd)
	return nil
}

func (s *sharedTranscode) readLoop(r io.ReadCloser, cmd *exec.Cmd) {
	defer func() {
		s.mu.Lock()
		s.stopped = true
		if s.idleTimer != nil {
			s.idleTimer.Stop()
			s.idleTimer = nil
		}
		if !s.initClosed {
			s.initClosed = true
			close(s.initReadyCh)
		}
		for ch := range s.clients {
			delete(s.clients, ch)
			close(ch)
		}
		s.mu.Unlock()

		_ = r.Close()
		_ = cmd.Wait()
		if s.onDone != nil {
			s.onDone(s)
		}
		close(s.doneCh)
	}()

	if s.isMP4 {
		s.readMP4Boxes(r)
		return
	}

	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			s.broadcast(chunk)
		}
		if err != nil {
			return
		}
	}
}

// readMP4Boxes separates the fMP4 initialization segment (ftyp+moov) from media fragments
// (moof+mdat) so late-joining viewers can start decoding immediately from a keyframe.
func (s *sharedTranscode) readMP4Boxes(r io.Reader) {
	var pending []byte
	var currentFrag []byte
	seenFirstMoof := false
	buf := make([]byte, 32*1024)

	for {
		n, err := r.Read(buf)
		if n > 0 {
			pending = append(pending, buf[:n]...)
			for len(pending) >= 8 {
				size32 := binary.BigEndian.Uint32(pending[0:4])
				boxType := string(pending[4:8])
				headerSize := 8
				boxSize := uint64(size32)

				if size32 == 1 {
					if len(pending) < 16 {
						break
					}
					boxSize = binary.BigEndian.Uint64(pending[8:16])
					headerSize = 16
				}
				if boxSize < uint64(headerSize) {
					// Corrupt or non-standard box size; fall back to raw pass-through.
					s.markInitReady()
					s.broadcastCopy(pending)
					pending = pending[:0]
					break
				}
				if uint64(len(pending)) < boxSize {
					break
				}

				box := make([]byte, int(boxSize))
				copy(box, pending[:int(boxSize)])
				pending = pending[int(boxSize):]

				if !seenFirstMoof && boxType != "moof" {
					s.appendInitBox(box)
					if boxType == "moov" {
						s.markInitReady()
					}
					continue
				}

				if boxType == "moof" {
					if !seenFirstMoof {
						seenFirstMoof = true
						s.markInitReady()
					}
					currentFrag = make([]byte, len(box))
					copy(currentFrag, box)
					s.broadcast(box)
					continue
				}

				if boxType == "mdat" && len(currentFrag) > 0 {
					if len(currentFrag)+len(box) <= transcodeMaxFragSize {
						frag := make([]byte, len(currentFrag)+len(box))
						copy(frag, currentFrag)
						copy(frag[len(currentFrag):], box)
						s.setLastFragment(frag)
					}
					currentFrag = nil
					s.broadcast(box)
					continue
				}

				s.broadcast(box)
			}
		}
		if err != nil {
			return
		}
	}
}

func (s *sharedTranscode) appendInitBox(box []byte) {
	s.mu.Lock()
	if len(s.initSeg)+len(box) <= transcodeMaxInitSize {
		s.initSeg = append(s.initSeg, box...)
	}
	s.mu.Unlock()
}

func (s *sharedTranscode) markInitReady() {
	s.mu.Lock()
	if !s.initClosed {
		s.initReady = true
		s.initClosed = true
		close(s.initReadyCh)
	}
	s.mu.Unlock()
}

func (s *sharedTranscode) setLastFragment(frag []byte) {
	s.mu.Lock()
	s.lastFragment = frag
	s.mu.Unlock()
}

func (s *sharedTranscode) broadcastCopy(data []byte) {
	if len(data) == 0 {
		return
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	s.broadcast(cp)
}

func (s *sharedTranscode) broadcast(chunk []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.clients {
		select {
		case ch <- chunk:
		default:
			// Drop oldest chunk for slow client to keep live latency bounded.
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- chunk:
			default:
			}
		}
	}
}

func (s *sharedTranscode) subscribe(ctx context.Context) (chan []byte, []byte, []byte, error) {
	if s.isMP4 {
		timer := time.NewTimer(transcodeInitTimeout)
		defer timer.Stop()
		select {
		case <-s.initReadyCh:
		case <-ctx.Done():
			return nil, nil, nil, ctx.Err()
		case <-timer.C:
			return nil, nil, nil, errors.New("timed out waiting for fMP4 init segment")
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return nil, nil, nil, errors.New("transcode session ended")
	}
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}

	ch := make(chan []byte, transcodeClientBuf)
	s.clients[ch] = struct{}{}

	var initCopy, fragCopy []byte
	if len(s.initSeg) > 0 {
		initCopy = make([]byte, len(s.initSeg))
		copy(initCopy, s.initSeg)
	}
	if len(s.lastFragment) > 0 {
		fragCopy = make([]byte, len(s.lastFragment))
		copy(fragCopy, s.lastFragment)
	}
	return ch, initCopy, fragCopy, nil
}

func (s *sharedTranscode) unsubscribe(ch chan []byte) {
	s.mu.Lock()
	if _, ok := s.clients[ch]; ok {
		delete(s.clients, ch)
		close(ch)
	}
	s.mu.Unlock()
}

func (s *sharedTranscode) clientCount() int {
	s.mu.RLock()
	n := len(s.clients)
	s.mu.RUnlock()
	return n
}

func (s *sharedTranscode) cancelIdleStop() {
	s.mu.Lock()
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}
	s.mu.Unlock()
}

func (s *sharedTranscode) scheduleIdleStop(delay time.Duration, onEvict func()) {
	s.mu.Lock()
	if s.stopped || len(s.clients) > 0 {
		s.mu.Unlock()
		return
	}
	if s.idleTimer != nil {
		s.idleTimer.Stop()
	}
	s.idleTimer = time.AfterFunc(delay, func() {
		s.mu.RLock()
		stillIdle := !s.stopped && len(s.clients) == 0
		s.mu.RUnlock()
		if !stillIdle {
			return
		}
		if onEvict != nil {
			onEvict()
		}
		s.stop()
	})
	s.mu.Unlock()
}

func (s *sharedTranscode) stop() {
	s.mu.Lock()
	cancel := s.cancel
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
