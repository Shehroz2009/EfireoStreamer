package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
)

func readAllFromTranscode(ctx context.Context, s *sharedTranscode, rd *transcodeReader) ([]byte, error) {
	var out bytes.Buffer
	buf := make([]byte, 16)
	for {
		n, err := s.read(ctx, rd, buf)
		if n > 0 {
			out.Write(buf[:n])
		}
		if err == io.EOF {
			return out.Bytes(), nil
		}
		if err != nil {
			return out.Bytes(), err
		}
	}
}

func TestCanJoin(t *testing.T) {
	if !canJoin(10, 10.04) {
		t.Fatalf("expected canJoin(10, 10.04) to be true")
	}
	if canJoin(10, 10.2) {
		t.Fatalf("expected canJoin(10, 10.2) to be false")
	}
}

func TestSharedTranscodeLateJoinerGetsFullStream(t *testing.T) {
	pr, pw := io.Pipe()
	s := newSharedTranscode(0, false, false)
	go s.pump(pr)

	rdA := s.attach()
	if rdA == nil {
		t.Fatalf("expected reader A to attach")
	}
	defer s.detach(rdA)

	chunk1 := []byte("0123456789abcdef")
	chunk2 := []byte("GHIJKLMNOPQRSTUV")
	if _, err := pw.Write(chunk1); err != nil {
		t.Fatalf("write chunk1: %v", err)
	}

	gotA1 := make([]byte, len(chunk1))
	n, err := s.read(context.Background(), rdA, gotA1)
	if err != nil || !bytes.Equal(gotA1[:n], chunk1) {
		t.Fatalf("reader A first read failed: n=%d err=%v got=%q", n, err, gotA1[:n])
	}

	// Late joiner attaches after chunk1 has already been written and read by A.
	rdB := s.attach()
	if rdB == nil {
		t.Fatalf("expected late reader B to attach")
	}
	defer s.detach(rdB)

	if _, err := pw.Write(chunk2); err != nil {
		t.Fatalf("write chunk2: %v", err)
	}
	if err := pw.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}

	restA, err := readAllFromTranscode(context.Background(), s, rdA)
	if err != nil {
		t.Fatalf("reader A readAll: %v", err)
	}
	gotA := append(gotA1[:n], restA...)

	gotB, err := readAllFromTranscode(context.Background(), s, rdB)
	if err != nil {
		t.Fatalf("reader B readAll: %v", err)
	}

	want := append(append([]byte{}, chunk1...), chunk2...)
	if !bytes.Equal(gotA, want) {
		t.Fatalf("reader A got %q, want %q", gotA, want)
	}
	if !bytes.Equal(gotB, want) {
		t.Fatalf("reader B got %q, want %q", gotB, want)
	}
}

func TestSharedTranscodeTrimDisablesJoin(t *testing.T) {
	pr, pw := io.Pipe()
	s := newSharedTranscode(0, false, false)
	s.maxBuffered = 16
	go s.pump(pr)

	rd := s.attach()
	if rd == nil {
		t.Fatalf("expected reader to attach")
	}
	defer s.detach(rd)

	payload := []byte("0123456789abcdefghijklmnopqrstuvwxyzABCD") // 40 bytes
	doneRead := make(chan []byte, 1)
	go func() {
		// Consume slowly enough in small pieces so trim triggers at least once.
		var out bytes.Buffer
		buf := make([]byte, 8)
		for {
			n, err := s.read(context.Background(), rd, buf)
			if n > 0 {
				out.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		doneRead <- out.Bytes()
	}()

	// Write in two chunks >= maxBuffered so pump trims before appending the second.
	if _, err := pw.Write(payload[:16]); err != nil {
		t.Fatalf("write part 1: %v", err)
	}
	// Wait until the reader consumes at least some bytes from part 1.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		pos := rd.pos
		s.mu.Unlock()
		if pos >= 16 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := pw.Write(payload[16:32]); err != nil {
		t.Fatalf("write part 2: %v", err)
	}
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		pos := rd.pos
		s.mu.Unlock()
		if pos >= 32 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := pw.Write(payload[32:]); err != nil {
		t.Fatalf("write part 3: %v", err)
	}
	_ = pw.Close()

	got := <-doneRead
	if !bytes.Equal(got, payload) {
		t.Fatalf("reader got %q (%d bytes), want %q (%d bytes)", got, len(got), payload, len(payload))
	}
	if late := s.attach(); late != nil {
		s.detach(late)
		t.Fatalf("expected attach() to return nil after trimming")
	}
}

func TestReadUnblocksOnContextCancel(t *testing.T) {
	s := newSharedTranscode(0, false, false)
	rd := s.attach()
	if rd == nil {
		t.Fatalf("expected reader to attach")
	}
	defer s.detach(rd)

	ctx, cancel := context.WithCancel(context.Background())
	stopWake := context.AfterFunc(ctx, func() {
		s.mu.Lock()
		s.cond.Broadcast()
		s.mu.Unlock()
	})
	defer stopWake()

	errCh := make(chan error, 1)
	go func() {
		buf := make([]byte, 16)
		_, err := s.read(ctx, rd, buf)
		errCh <- err
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case err := <-errCh:
		if err == nil {
			t.Fatalf("expected non-nil error on canceled context")
		}
	case <-time.After(time.Second):
		t.Fatalf("read did not unblock within 1s after context cancel")
	}
}

func TestTranscodeHubDoesNotReuseFailedZeroByteSession(t *testing.T) {
	s := newSharedTranscode(0, false, false)
	s.mu.Lock()
	s.done = true
	s.total = 0
	rd := s.attachLocked()
	s.mu.Unlock()
	if rd != nil {
		s.detach(rd)
		t.Fatalf("expected attachLocked() to return nil for failed 0-byte session")
	}
}

func TestTranscodeHubDoesNotReuseFinishedLiveSession(t *testing.T) {
	s := newSharedTranscode(0, true, true)
	s.mu.Lock()
	s.done = true
	s.total = 1024
	rd := s.attachLocked()
	s.mu.Unlock()
	if rd != nil {
		s.detach(rd)
		t.Fatalf("expected attachLocked() to return nil for finished live session")
	}
}

func TestTranscodeHubLiveAudioJoinsAtLiveEdge(t *testing.T) {
	s := newSharedTranscode(0, true, true)
	s.mu.Lock()
	s.data = make([]byte, 32768)
	s.total = 32768
	rd := s.attachLocked()
	s.mu.Unlock()
	if rd == nil {
		t.Fatalf("expected attachLocked() to succeed for active live audio session")
	}
	defer s.detach(rd)
	want := int64(32768 - liveEdgeBackBytes)
	if rd.pos != want {
		t.Fatalf("expected late live audio reader to start at %d, got %d", want, rd.pos)
	}
}

func TestTimeEndpoint(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/time", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	cc := rec.Header().Get("Cache-Control")
	if !strings.Contains(cc, "no-store") {
		t.Fatalf("expected Cache-Control containing no-store, got %q", cc)
	}
	var payload struct {
		ServerTimeMs float64 `json:"serverTimeMs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	nowMs := float64(time.Now().UnixNano()) / 1e6
	diff := payload.ServerTimeMs - nowMs
	if diff < -5000 || diff > 5000 {
		t.Fatalf("serverTimeMs out of range: got %f, now %f", payload.ServerTimeMs, nowMs)
	}
}

func TestBuildTranscodeArgsLiveRadioLowLatency(t *testing.T) {
	track := media.Track{
		Path:   "https://stream.example.com/radio.mp3",
		Kind:   media.KindAudio,
		IsLive: true,
	}
	args, ct := buildTranscodeArgs(track, 0, player.QualityOriginal)
	if ct != "audio/mpeg" {
		t.Fatalf("expected audio/mpeg, got %s", ct)
	}
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"-user_agent",
		"-reconnect_on_network_error 1",
		"-probesize 32768",
		"-analyzeduration 1000000",
		"-fflags +nobuffer",
		"-flush_packets 1",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected live radio ffmpeg args to contain %q, got: %s", want, joined)
		}
	}
}

func TestQREndpoint(t *testing.T) {
	srv := newTestServer(t)

	// Missing text -> 400
	req := httptest.NewRequest(http.MethodGet, "/api/qr", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing text, got %d", rec.Code)
	}

	// Valid URL -> crisp SVG
	req = httptest.NewRequest(http.MethodGet, "/api/qr?text=http://192.168.1.10:8080/", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "image/svg+xml") {
		t.Fatalf("expected image/svg+xml content type, got %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<svg") || !strings.Contains(body, "<path") {
		t.Fatalf("expected valid SVG QR body, got: %.120s", body)
	}
}

func TestBuildTranscodeArgsVideoQualityPresets(t *testing.T) {
	track := media.Track{Path: "/tmp/movie.mkv", Kind: media.KindVideo}
	args, ct := buildTranscodeArgs(track, 0, player.Quality720p)
	if ct != "video/mp4" {
		t.Fatalf("expected video/mp4, got %s", ct)
	}
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"-preset veryfast",
		"-profile:v high",
		"-level 4.0",
		"flags=lanczos",
		"-crf 22",
		"-maxrate 2800k",
		"-bufsize 5600k",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected 720p ffmpeg args to contain %q, got: %s", want, joined)
		}
	}
	for _, bad := range []string{"ultrafast", "zerolatency", "fast_bilinear"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("expected 720p ffmpeg args not to contain %q, got: %s", bad, joined)
		}
	}
}
