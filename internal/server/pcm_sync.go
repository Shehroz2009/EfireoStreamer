package server

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
	"efireostreamer/internal/sysaudio"
)

const (
	pcmLeadMs          = 350
	pcmMediaLeadMs     = 500
	pcmChunkMs         = 40
	pcmIdleGrace       = 5 * time.Second
	pcmDefaultRate     = 48000
	pcmDefaultChannels = 2
	pcmHeaderBytes     = 12
)

// encodePCMFrame packs a 12-byte little-endian header (playAtServerMs uint64,
// sampleRate uint32) followed by interleaved int16 LE PCM audio samples.
func encodePCMFrame(playAtServerMs uint64, sampleRate uint32, pcm []byte) []byte {
	frame := make([]byte, pcmHeaderBytes+len(pcm))
	binary.LittleEndian.PutUint64(frame[0:8], playAtServerMs)
	binary.LittleEndian.PutUint32(frame[8:12], sampleRate)
	copy(frame[pcmHeaderBytes:], pcm)
	return frame
}

func parseWAVFormat(hdr []byte) (sampleRate int, channels int, ok bool) {
	if len(hdr) < 44 {
		return 0, 0, false
	}
	ch := int(binary.LittleEndian.Uint16(hdr[22:24]))
	sr := int(binary.LittleEndian.Uint32(hdr[24:28]))
	bps := int(binary.LittleEndian.Uint16(hdr[34:36]))
	if ch <= 0 || ch > 8 || sr < 8000 || sr > 192000 || bps != 16 {
		return 0, 0, false
	}
	return sr, ch, true
}

type pcmMsg struct {
	isText bool
	data   []byte
}

type pcmClient struct {
	ch chan pcmMsg
}

type pcmSourceSpec struct {
	key        string
	kind       string // "sys-wav", "sys-mp3", "radio", "media"
	srcURL     string
	isYouTube  bool
	trackID    int
	sampleRate int
	channels   int
	startPos   float64
	anchorMs   float64
	rate       float64
	playing    bool
}

type pcmSyncHub struct {
	s *Server

	mu            sync.Mutex
	clients       map[*pcmClient]struct{}
	closed        bool
	watching      bool
	watchCancel   context.CancelFunc
	prodRunning   bool
	prodKey       string
	prodKind      string
	prodTrackID   int
	prodStartPos  float64
	prodAnchorMs  float64
	prodRate      float64
	prodCancel    context.CancelFunc
	sampleRate    int
	channels      int
	idleTimer     *time.Timer
}

func newPCMSyncHub(s *Server) *pcmSyncHub {
	return &pcmSyncHub{
		s:          s,
		clients:    make(map[*pcmClient]struct{}),
		sampleRate: pcmDefaultRate,
		channels:   pcmDefaultChannels,
	}
}

func (h *pcmSyncHub) Close() {
	h.mu.Lock()
	h.closed = true
	watchCancel := h.watchCancel
	h.watchCancel = nil
	h.watching = false
	prodCancel := h.prodCancel
	h.prodCancel = nil
	h.prodRunning = false
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	clients := make([]*pcmClient, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
		delete(h.clients, c)
	}
	h.mu.Unlock()

	if watchCancel != nil {
		watchCancel()
	}
	if prodCancel != nil {
		prodCancel()
	}
	for _, c := range clients {
		close(c.ch)
	}
}

func (h *pcmSyncHub) sourceFromSnapshot(snap player.Snapshot) (pcmSourceSpec, bool) {
	if snap.Mode == player.ModeSystemAudio && h.s.cfg.Broadcaster != nil {
		if h.s.cfg.Broadcaster.StreamFormat() == sysaudio.FormatWAV {
			sr, ch, parsed := parseWAVFormat(h.s.cfg.Broadcaster.WAVHeader())
			if !parsed {
				sr, ch = pcmDefaultRate, pcmDefaultChannels
			}
			return pcmSourceSpec{
				key:        "sys-wav",
				kind:       "sys-wav",
				sampleRate: sr,
				channels:   ch,
				playing:    snap.Playing,
			}, true
		}
		if h.s.hasFFmpeg {
			return pcmSourceSpec{
				key:        "sys-mp3",
				kind:       "sys-mp3",
				sampleRate: pcmDefaultRate,
				channels:   pcmDefaultChannels,
				playing:    snap.Playing,
			}, true
		}
		return pcmSourceSpec{}, false
	}

	if snap.Mode == player.ModeMedia && snap.CurrentTrack != nil && h.s.hasFFmpeg {
		track := snap.CurrentTrack
		if track.IsLive {
			return pcmSourceSpec{
				key:        fmt.Sprintf("live-%d-%s", track.ID, track.SourceURL),
				kind:       "radio",
				srcURL:     track.SourceURL,
				isYouTube:  track.IsYouTube,
				trackID:    track.ID,
				sampleRate: pcmDefaultRate,
				channels:   pcmDefaultChannels,
				playing:    snap.Playing,
			}, true
		}
		src := track.Path
		if track.IsRemote() {
			src = track.SourceURL
		}
		rate := snap.Rate
		if rate <= 0 {
			rate = 1
		}
		startPos := snap.Position
		anchorMs := float64(snap.ServerTimeMs)
		if snap.Playing {
			nowMs := float64(time.Now().UnixNano()) / 1e6
			elapsed := math.Max(0, (nowMs-float64(snap.ServerTimeMs))/1000.0) * rate
			startPos = snap.Position + elapsed + (float64(pcmMediaLeadMs)/1000.0)*rate
			anchorMs = nowMs + float64(pcmMediaLeadMs)
		}
		return pcmSourceSpec{
			key:        fmt.Sprintf("media-%d", track.ID),
			kind:       "media",
			srcURL:     src,
			isYouTube:  track.IsYouTube,
			trackID:    track.ID,
			sampleRate: pcmDefaultRate,
			channels:   pcmDefaultChannels,
			startPos:   startPos,
			anchorMs:   anchorMs,
			rate:       rate,
			playing:    snap.Playing,
		}, true
	}

	return pcmSourceSpec{}, false
}

func (h *pcmSyncHub) currentSource() (pcmSourceSpec, bool) {
	return h.sourceFromSnapshot(h.s.cfg.Engine.Snapshot())
}

func (h *pcmSyncHub) syncToSnapshotLocked(snap player.Snapshot) {
	spec, ok := h.sourceFromSnapshot(snap)
	if !ok || !spec.playing {
		if h.prodRunning {
			cancel := h.prodCancel
			h.prodCancel = nil
			h.prodRunning = false
			h.prodKey = ""
			h.broadcastLocked(pcmMsg{isText: true, data: []byte(`{"type":"flush"}`)})
			if cancel != nil {
				cancel()
			}
		}
		return
	}

	needRestart := !h.prodRunning || h.prodKey != spec.key || h.prodKind != spec.kind
	if !needRestart && spec.kind == "media" {
		if math.Abs(h.prodRate-spec.rate) > 0.01 {
			needRestart = true
		} else {
			expectedPos := h.prodStartPos + ((float64(snap.ServerTimeMs) - h.prodAnchorMs) / 1000.0 * h.prodRate)
			if math.Abs(expectedPos-snap.Position) > 0.8 {
				needRestart = true
			}
		}
	}

	if !needRestart {
		return
	}

	if h.prodCancel != nil {
		h.prodCancel()
	}
	if h.prodRunning {
		h.broadcastLocked(pcmMsg{isText: true, data: []byte(`{"type":"flush"}`)})
	}

	ctx, cancel := context.WithCancel(context.Background())
	h.prodCancel = cancel
	h.prodRunning = true
	h.prodKey = spec.key
	h.prodKind = spec.kind
	h.prodTrackID = spec.trackID
	h.prodStartPos = spec.startPos
	h.prodAnchorMs = spec.anchorMs
	h.prodRate = spec.rate
	h.sampleRate = spec.sampleRate
	h.channels = spec.channels
	go h.runProducer(ctx, spec)
}

func (h *pcmSyncHub) watchEngine(ctx context.Context) {
	ch := h.s.cfg.Engine.Subscribe()
	defer h.s.cfg.Engine.Unsubscribe(ch)
	for {
		select {
		case <-ctx.Done():
			return
		case snap, ok := <-ch:
			if !ok {
				return
			}
			h.mu.Lock()
			if !h.closed && len(h.clients) > 0 {
				h.syncToSnapshotLocked(snap)
			}
			h.mu.Unlock()
		}
	}
}

func (h *pcmSyncHub) subscribe() (*pcmClient, int, int, bool) {
	snap := h.s.cfg.Engine.Snapshot()
	spec, ok := h.sourceFromSnapshot(snap)
	if !ok {
		return nil, 0, 0, false
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, 0, 0, false
	}
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}

	if !h.watching {
		wctx, wcancel := context.WithCancel(context.Background())
		h.watchCancel = wcancel
		h.watching = true
		go h.watchEngine(wctx)
	}

	h.syncToSnapshotLocked(snap)

	c := &pcmClient{ch: make(chan pcmMsg, 24)}
	h.clients[c] = struct{}{}
	return c, spec.sampleRate, spec.channels, true
}

func (h *pcmSyncHub) unsubscribe(c *pcmClient) {
	h.mu.Lock()
	if _, exists := h.clients[c]; !exists {
		h.mu.Unlock()
		return
	}
	delete(h.clients, c)
	close(c.ch)
	if len(h.clients) == 0 && !h.closed {
		if h.idleTimer != nil {
			h.idleTimer.Stop()
		}
		h.idleTimer = time.AfterFunc(pcmIdleGrace, func() {
			h.mu.Lock()
			if len(h.clients) == 0 {
				wcancel := h.watchCancel
				h.watchCancel = nil
				h.watching = false
				pcancel := h.prodCancel
				h.prodCancel = nil
				h.prodRunning = false
				h.prodKey = ""
				h.mu.Unlock()
				if wcancel != nil {
					wcancel()
				}
				if pcancel != nil {
					pcancel()
				}
				return
			}
			h.mu.Unlock()
		})
	}
	h.mu.Unlock()
}

func (h *pcmSyncHub) broadcast(msg pcmMsg) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.broadcastLocked(msg)
}

func (h *pcmSyncHub) broadcastLocked(msg pcmMsg) {
	for c := range h.clients {
		select {
		case c.ch <- msg:
		default:
			if msg.isText {
				select {
				case <-c.ch:
				default:
				}
				select {
				case c.ch <- msg:
				default:
				}
				continue
			}
			// Drop oldest audio frame for slow client so it stays near the live edge.
			select {
			case <-c.ch:
			default:
			}
			select {
			case c.ch <- msg:
			default:
			}
		}
	}
}

func (h *pcmSyncHub) runProducer(ctx context.Context, spec pcmSourceSpec) {
	defer func() {
		h.mu.Lock()
		if h.prodKey == spec.key && h.prodAnchorMs == spec.anchorMs {
			h.prodRunning = false
			h.prodCancel = nil
			h.prodKey = ""
		}
		h.mu.Unlock()
	}()

	bytesPerFrame := spec.sampleRate * spec.channels * 2 * pcmChunkMs / 1000
	if bytesPerFrame <= 0 {
		return
	}
	bytesPerMs := float64(spec.sampleRate*spec.channels*2) / 1000.0
	var nextPlayMs float64

	emitLivePCM := func(chunk []byte) {
		nowMs := float64(time.Now().UnixNano()) / 1e6
		if nextPlayMs == 0 || nextPlayMs < nowMs+60 || nextPlayMs > nowMs+1500 {
			nextPlayMs = nowMs + pcmLeadMs
		}
		frame := encodePCMFrame(uint64(nextPlayMs), uint32(spec.sampleRate), chunk)
		h.broadcast(pcmMsg{isText: false, data: frame})
		nextPlayMs += float64(len(chunk)) / bytesPerMs
	}

	if spec.kind == "sys-wav" && h.s.cfg.Broadcaster != nil {
		sub := h.s.cfg.Broadcaster.Subscribe()
		defer h.s.cfg.Broadcaster.Unsubscribe(sub)
		var acc []byte
		for {
			select {
			case <-ctx.Done():
				return
			case data, ok := <-sub:
				if !ok {
					return
				}
				acc = append(acc, data...)
				for len(acc) >= bytesPerFrame {
					emitLivePCM(acc[:bytesPerFrame])
					acc = acc[bytesPerFrame:]
				}
			}
		}
	}

	var args []string
	var stdinReader io.ReadCloser
	anchorMs := spec.anchorMs

	if spec.kind == "sys-mp3" && h.s.cfg.Broadcaster != nil {
		sub := h.s.cfg.Broadcaster.Subscribe()
		defer h.s.cfg.Broadcaster.Unsubscribe(sub)
		pr, pw := io.Pipe()
		stdinReader = pr
		go func() {
			defer pw.Close()
			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-sub:
					if !ok {
						return
					}
					if _, err := pw.Write(data); err != nil {
						return
					}
				}
			}
		}()
		args = []string{
			"-hide_banner", "-loglevel", "error",
			"-fflags", "+nobuffer",
			"-i", "pipe:0",
			"-vn", "-ac", "2", "-ar", "48000",
			"-f", "s16le", "pipe:1",
		}
	} else if spec.kind == "radio" {
		srcURL := spec.srcURL
		if spec.isYouTube {
			resolved, err := media.ResolveYouTubeStreamURL(spec.srcURL, true)
			if err != nil || ctx.Err() != nil {
				return
			}
			srcURL = resolved
		}
		args = []string{
			"-hide_banner", "-loglevel", "error",
			"-user_agent", media.BrowserUserAgent,
			"-reconnect", "1",
			"-reconnect_streamed", "1",
			"-reconnect_on_network_error", "1",
			"-reconnect_delay_max", "5",
			"-probesize", "32768",
			"-analyzeduration", "1000000",
			"-fflags", "+nobuffer",
			"-i", srcURL,
			"-vn", "-ac", "2", "-ar", "48000",
			"-f", "s16le", "pipe:1",
		}
	} else {
		// Non-live media (local audio, local video in "audio only", YouTube VOD in "audio only").
		srcURL := spec.srcURL
		startPos := spec.startPos
		rate := spec.rate
		if rate <= 0 {
			rate = 1
		}
		if spec.isYouTube {
			resolved, err := media.ResolveYouTubeStreamURL(spec.srcURL, true)
			if err != nil || ctx.Err() != nil {
				return
			}
			srcURL = resolved
			nowMs := float64(time.Now().UnixNano()) / 1e6
			if nowMs > anchorMs-200 {
				shiftSec := (nowMs - anchorMs + float64(pcmMediaLeadMs)) / 1000.0
				startPos += shiftSec * rate
				anchorMs = nowMs + float64(pcmMediaLeadMs)
			}
		}

		args = []string{"-hide_banner", "-loglevel", "error"}
		if media.IsRemoteURL(srcURL) {
			args = append(args,
				"-user_agent", media.BrowserUserAgent,
				"-reconnect", "1",
				"-reconnect_streamed", "1",
				"-reconnect_on_network_error", "1",
				"-reconnect_delay_max", "5",
			)
		}
		// Hybrid fast + sample-accurate seek so PCM aligns to the exact millisecond with <video>.
		if startPos > 5.0 {
			args = append(args, "-ss", fmt.Sprintf("%.3f", startPos-3.0))
			args = append(args, "-i", srcURL)
			args = append(args, "-ss", "3.000")
		} else {
			args = append(args, "-i", srcURL)
			if startPos > 0.05 {
				args = append(args, "-ss", fmt.Sprintf("%.3f", startPos))
			}
		}
		if math.Abs(rate-1.0) > 0.01 && rate >= 0.5 && rate <= 2.0 {
			args = append(args, "-af", fmt.Sprintf("atempo=%.2f", rate))
		}
		args = append(args, "-vn", "-ac", "2", "-ar", "48000", "-f", "s16le", "pipe:1")
		nextPlayMs = anchorMs
	}

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	if stdinReader != nil {
		cmd.Stdin = stdinReader
	}
	cmd.Stderr = io.Discard
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	defer func() {
		_ = stdout.Close()
		_ = cmd.Wait()
	}()

	buf := make([]byte, bytesPerFrame)
	for {
		if ctx.Err() != nil {
			return
		}
		if _, err := io.ReadFull(stdout, buf); err != nil {
			return
		}
		if spec.kind == "media" {
			nowMs := float64(time.Now().UnixNano()) / 1e6
			if nextPlayMs == 0 {
				nextPlayMs = nowMs + float64(pcmMediaLeadMs)
			}
			// Pace output in Go instead of FFmpeg -re so hybrid -ss trim runs instantly
			// and frames stay strictly locked to anchorMs (~450ms ahead of server clock).
			if ahead := nextPlayMs - nowMs; ahead > 550 {
				waitDur := time.Duration(ahead-450) * time.Millisecond
				timer := time.NewTimer(waitDur)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
			}
			frame := encodePCMFrame(uint64(nextPlayMs), uint32(spec.sampleRate), buf)
			h.broadcast(pcmMsg{isText: false, data: frame})
			nextPlayMs += float64(len(buf)) / bytesPerMs
		} else {
			emitLivePCM(buf)
		}
	}
}

func (s *Server) handlePCMSyncWS(w http.ResponseWriter, r *http.Request) {
	if s.pcmHub == nil {
		http.NotFound(w, r)
		return
	}
	client, sr, ch, ok := s.pcmHub.subscribe()
	if !ok {
		http.Error(w, "synchronized PCM stream unavailable for current mode", http.StatusNotFound)
		return
	}
	defer s.pcmHub.unsubscribe(client)

	ws, err := upgradeWebSocket(w, r)
	if err != nil {
		return
	}
	defer ws.Close()

	_ = ws.WriteJSON("config", map[string]any{
		"sampleRate": sr,
		"channels":   ch,
		"leadMs":     pcmLeadMs,
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-done:
			return
		case msg, ok := <-client.ch:
			if !ok {
				return
			}
			var werr error
			if msg.isText {
				werr = ws.WriteText(msg.data)
			} else {
				werr = ws.WriteBinary(msg.data)
			}
			if werr != nil {
				return
			}
		}
	}
}
