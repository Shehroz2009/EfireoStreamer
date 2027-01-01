package webrtcstream

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os/exec"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"

	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
	"efireostreamer/internal/sysaudio"
)

const (
	webrtcIdleGrace   = 5 * time.Second
	webrtcDriftWindow = 2.5
)

// Config configures the shared WebRTC RTP fan-out hub.
type Config struct {
	Engine      *player.Engine
	Broadcaster *sysaudio.Broadcaster
}

type feederKey struct {
	mode    player.Mode
	trackID int
	quality player.Quality
	playing bool
}

// Hub fans out a single shared FFmpeg -> RTP feed over WebRTC to all connected peers.
type Hub struct {
	engine      *player.Engine
	broadcaster *sysaudio.Broadcaster

	audioTrack *webrtc.TrackLocalStaticRTP
	videoTrack *webrtc.TrackLocalStaticRTP

	audioUDP *net.UDPConn
	videoUDP *net.UDPConn

	mu           sync.Mutex
	peers        map[*webrtc.PeerConnection]struct{}
	closed       bool
	feederCancel context.CancelFunc
	feederDone   chan struct{}
	feederKey    feederKey
	feederStart  float64
	feederTime   time.Time
	idleTimer    *time.Timer

	subCh  chan player.Snapshot
	stopCh chan struct{}
	wg     sync.WaitGroup
}

// NewHub creates a WebRTC streaming hub backed by loopback UDP RTP sockets.
func NewHub(cfg Config) (*Hub, error) {
	if cfg.Engine == nil {
		return nil, errors.New("webrtc hub requires engine")
	}

	audioTrack, err := webrtc.NewTrackLocalStaticRTP(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: 48000, Channels: 2},
		"audio",
		"efireostreamer",
	)
	if err != nil {
		return nil, fmt.Errorf("create opus track: %w", err)
	}
	videoTrack, err := webrtc.NewTrackLocalStaticRTP(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH264, ClockRate: 90000},
		"video",
		"efireostreamer",
	)
	if err != nil {
		return nil, fmt.Errorf("create h264 track: %w", err)
	}

	audioUDP, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		return nil, fmt.Errorf("listen audio udp: %w", err)
	}
	videoUDP, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		_ = audioUDP.Close()
		return nil, fmt.Errorf("listen video udp: %w", err)
	}

	h := &Hub{
		engine:      cfg.Engine,
		broadcaster: cfg.Broadcaster,
		audioTrack:  audioTrack,
		videoTrack:  videoTrack,
		audioUDP:    audioUDP,
		videoUDP:    videoUDP,
		peers:       make(map[*webrtc.PeerConnection]struct{}),
		subCh:       cfg.Engine.Subscribe(),
		stopCh:      make(chan struct{}),
	}

	h.wg.Add(3)
	go h.pumpUDP(audioUDP, audioTrack)
	go h.pumpUDP(videoUDP, videoTrack)
	go h.watchState()

	return h, nil
}

func (h *Hub) pumpUDP(conn *net.UDPConn, track *webrtc.TrackLocalStaticRTP) {
	defer h.wg.Done()
	buf := make([]byte, 2048)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if n > 0 {
			if _, werr := track.Write(buf[:n]); werr != nil && !errors.Is(werr, io.ErrClosedPipe) {
				// Ignore transient write errors when no peers are active.
			}
		}
		if err != nil {
			return
		}
	}
}

func (h *Hub) watchState() {
	defer h.wg.Done()
	for {
		select {
		case <-h.stopCh:
			return
		case snap, ok := <-h.subCh:
			if !ok {
				return
			}
			h.onStateChange(snap)
		}
	}
}

func (h *Hub) onStateChange(snap player.Snapshot) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || len(h.peers) == 0 {
		return
	}
	h.ensureFeederLocked(snap)
}

func keyFromSnapshot(snap player.Snapshot) feederKey {
	tid := -1
	if snap.CurrentTrack != nil {
		tid = snap.CurrentTrack.ID
	}
	return feederKey{
		mode:    snap.Mode,
		trackID: tid,
		quality: snap.Quality,
		playing: snap.Playing,
	}
}

func (h *Hub) ensureFeederLocked(snap player.Snapshot) {
	if !snap.Playing {
		h.stopFeederLocked()
		return
	}
	if snap.Mode == player.ModeMedia && snap.CurrentTrack == nil {
		h.stopFeederLocked()
		return
	}
	if snap.Mode == player.ModeSystemAudio && h.broadcaster == nil {
		h.stopFeederLocked()
		return
	}

	nextKey := keyFromSnapshot(snap)
	if h.feederCancel != nil && h.feederKey == nextKey {
		if snap.Mode == player.ModeSystemAudio {
			return
		}
		estPos := h.feederStart + time.Since(h.feederTime).Seconds()
		if math.Abs(estPos-snap.Position) <= webrtcDriftWindow {
			return
		}
	}

	h.stopFeederLocked()
	h.startFeederLocked(snap, nextKey)
}

func (h *Hub) startFeederLocked(snap player.Snapshot, key feederKey) {
	audioPort := h.audioUDP.LocalAddr().(*net.UDPAddr).Port
	videoPort := h.videoUDP.LocalAddr().(*net.UDPAddr).Port
	startSec := snap.Position
	if startSec < 0 {
		startSec = 0
	}

	args, useStdin := buildWebRTCFFmpegArgs(snap, h.broadcaster, startSec, videoPort, audioPort)
	if len(args) == 0 {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	cmd.Stderr = io.Discard

	var stdin io.WriteCloser
	if useStdin {
		pipe, err := cmd.StdinPipe()
		if err != nil {
			cancel()
			return
		}
		stdin = pipe
	}

	if err := cmd.Start(); err != nil {
		cancel()
		return
	}

	done := make(chan struct{})
	h.feederCancel = cancel
	h.feederDone = done
	h.feederKey = key
	h.feederStart = startSec
	h.feederTime = time.Now()

	go func() {
		defer close(done)
		if useStdin && h.broadcaster != nil && stdin != nil {
			h.feedSystemAudio(ctx, stdin)
		}
		_ = cmd.Wait()
	}()
}

func (h *Hub) feedSystemAudio(ctx context.Context, stdin io.WriteCloser) {
	defer stdin.Close()
	if hdr := h.broadcaster.WAVHeader(); len(hdr) > 0 {
		if _, err := stdin.Write(hdr); err != nil {
			return
		}
	}
	ch := h.broadcaster.Subscribe()
	defer h.broadcaster.Unsubscribe(ch)
	for {
		select {
		case <-ctx.Done():
			return
		case chunk, ok := <-ch:
			if !ok {
				return
			}
			if _, err := stdin.Write(chunk); err != nil {
				return
			}
		}
	}
}

func (h *Hub) stopFeederLocked() {
	cancel := h.feederCancel
	h.feederCancel = nil
	h.feederDone = nil
	if cancel != nil {
		cancel()
	}
}

// HandleOffer negotiates a LAN-only WebRTC PeerConnection for a recvonly browser viewer.
func (h *Hub) HandleOffer(offerSDP string) (string, error) {
	if offerSDP == "" {
		return "", errors.New("empty SDP offer")
	}

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return "", errors.New("webrtc hub closed")
	}
	h.mu.Unlock()

	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return "", fmt.Errorf("create peer connection: %w", err)
	}

	audioSender, err := pc.AddTrack(h.audioTrack)
	if err != nil {
		_ = pc.Close()
		return "", fmt.Errorf("add audio track: %w", err)
	}
	go drainRTCP(audioSender)

	videoSender, err := pc.AddTrack(h.videoTrack)
	if err != nil {
		_ = pc.Close()
		return "", fmt.Errorf("add video track: %w", err)
	}
	go drainRTCP(videoSender)

	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		switch state {
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed, webrtc.PeerConnectionStateDisconnected:
			h.removePeer(pc)
			_ = pc.Close()
		}
	})

	if err := pc.SetRemoteDescription(webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  offerSDP,
	}); err != nil {
		_ = pc.Close()
		return "", fmt.Errorf("set remote description: %w", err)
	}

	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		_ = pc.Close()
		return "", fmt.Errorf("create answer: %w", err)
	}

	gatherComplete := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		_ = pc.Close()
		return "", fmt.Errorf("set local description: %w", err)
	}

	select {
	case <-gatherComplete:
	case <-time.After(5 * time.Second):
	}

	local := pc.LocalDescription()
	if local == nil {
		_ = pc.Close()
		return "", errors.New("missing local SDP description")
	}

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		_ = pc.Close()
		return "", errors.New("webrtc hub closed")
	}
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	h.peers[pc] = struct{}{}
	h.ensureFeederLocked(h.engine.Snapshot())
	h.mu.Unlock()

	return local.SDP, nil
}

func (h *Hub) removePeer(pc *webrtc.PeerConnection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.peers[pc]; !ok {
		return
	}
	delete(h.peers, pc)
	if len(h.peers) == 0 && !h.closed {
		if h.idleTimer != nil {
			h.idleTimer.Stop()
		}
		h.idleTimer = time.AfterFunc(webrtcIdleGrace, func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			if len(h.peers) == 0 {
				h.stopFeederLocked()
			}
		})
	}
}

// PeerCount returns the number of registered WebRTC viewers.
func (h *Hub) PeerCount() int {
	h.mu.Lock()
	n := len(h.peers)
	h.mu.Unlock()
	return n
}

// Close shuts down all peer connections, the FFmpeg feeder, and UDP sockets.
func (h *Hub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	h.stopFeederLocked()
	peers := make([]*webrtc.PeerConnection, 0, len(h.peers))
	for pc := range h.peers {
		peers = append(peers, pc)
		delete(h.peers, pc)
	}
	h.mu.Unlock()

	close(h.stopCh)
	h.engine.Unsubscribe(h.subCh)
	_ = h.audioUDP.Close()
	_ = h.videoUDP.Close()
	for _, pc := range peers {
		_ = pc.Close()
	}
	h.wg.Wait()
}

func drainRTCP(sender *webrtc.RTPSender) {
	buf := make([]byte, 1500)
	for {
		if _, _, err := sender.Read(buf); err != nil {
			return
		}
	}
}

// buildWebRTCFFmpegArgs constructs low-latency RTP arguments for WebRTC streaming.
func buildWebRTCFFmpegArgs(snap player.Snapshot, b *sysaudio.Broadcaster, startSec float64, videoPort, audioPort int) ([]string, bool) {
	audioTarget := fmt.Sprintf("rtp://127.0.0.1:%d", audioPort)
	videoTarget := fmt.Sprintf("rtp://127.0.0.1:%d", videoPort)

	if snap.Mode == player.ModeSystemAudio {
		if b == nil {
			return nil, false
		}
		inFmt := "wav"
		if b.StreamFormat() == sysaudio.FormatMP3 {
			inFmt = "mp3"
		}
		args := []string{
			"-hide_banner", "-loglevel", "error",
			"-f", inFmt, "-i", "pipe:0",
			"-vn",
			"-c:a", "libopus", "-b:a", "96k", "-ar", "48000", "-ac", "2",
			"-application", "lowdelay",
			"-f", "rtp", "-payload_type", "111", audioTarget,
		}
		return args, true
	}

	if snap.CurrentTrack == nil {
		return nil, false
	}
	track := snap.CurrentTrack

	args := []string{"-hide_banner", "-loglevel", "error", "-re"}
	if startSec > 0.5 {
		args = append(args, "-ss", fmt.Sprintf("%.2f", startSec))
	}
	args = append(args, "-i", track.Path)

	if track.Kind == media.KindAudio || snap.Quality == player.QualityAudio {
		args = append(args,
			"-vn",
			"-c:a", "libopus", "-b:a", "96k", "-ar", "48000", "-ac", "2",
			"-application", "lowdelay",
			"-f", "rtp", "-payload_type", "111", audioTarget,
		)
		return args, false
	}

	// Video + audio RTP outputs.
	args = append(args,
		"-map", "0:v:0?",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-tune", "zerolatency",
		"-profile:v", "baseline",
		"-level", "3.1",
		"-pix_fmt", "yuv420p",
		"-g", "30",
		"-keyint_min", "30",
	)
	switch snap.Quality {
	case player.Quality720p:
		args = append(args, "-vf", "scale=-2:'min(720,ih)':flags=fast_bilinear", "-b:v", "2200k", "-maxrate", "2600k", "-bufsize", "4400k")
	case player.Quality480p:
		args = append(args, "-vf", "scale=-2:'min(480,ih)':flags=fast_bilinear", "-b:v", "1000k", "-maxrate", "1200k", "-bufsize", "2000k")
	case player.Quality360p:
		args = append(args, "-vf", "scale=-2:'min(360,ih)':flags=fast_bilinear", "-b:v", "500k", "-maxrate", "650k", "-bufsize", "1000k")
	default:
		args = append(args, "-b:v", "2500k", "-maxrate", "3000k", "-bufsize", "5000k")
	}
	args = append(args,
		"-f", "rtp", "-payload_type", "96", videoTarget,
		"-map", "0:a:0?",
		"-c:a", "libopus", "-b:a", "96k", "-ar", "48000", "-ac", "2",
		"-application", "lowdelay",
		"-f", "rtp", "-payload_type", "111", audioTarget,
	)
	return args, false
}
