package server

import (
	"context"
	"encoding/binary"
	"io"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"lanstream/internal/media"
	"lanstream/internal/player"
	"lanstream/internal/sysaudio"
)

const (
	pcmLeadMs          = 350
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

type pcmClient struct {
	ch chan []byte
}

type pcmSyncHub struct {
	s *Server

	mu         sync.Mutex
	clients    map[*pcmClient]struct{}
	closed     bool
	running    bool
	sourceKey  string
	sampleRate int
	channels   int
	cancel     context.CancelFunc
	idleTimer  *time.Timer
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
	cancel := h.cancel
	h.cancel = nil
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	clients := make([]*pcmClient, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
		delete(h.clients, c)
	}
	h.running = false
	h.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	for _, c := range clients {
		close(c.ch)
	}
}

func (h *pcmSyncHub) currentSource() (key string, kind string, url string, sampleRate int, channels int, ok bool) {
	snap := h.s.cfg.Engine.Snapshot()
	if snap.Mode == player.ModeSystemAudio && h.s.cfg.Broadcaster != nil {
		if h.s.cfg.Broadcaster.StreamFormat() == sysaudio.FormatWAV {
			sr, ch, parsed := parseWAVFormat(h.s.cfg.Broadcaster.WAVHeader())
			if !parsed {
				sr, ch = pcmDefaultRate, pcmDefaultChannels
			}
			return "sys-wav", "sys-wav", "", sr, ch, true
		}
		if h.s.hasFFmpeg {
			return "sys-mp3", "sys-mp3", "", pcmDefaultRate, pcmDefaultChannels, true
		}
		return "", "", "", 0, 0, false
	}

	if snap.Mode == player.ModeMedia && snap.CurrentTrack != nil && snap.CurrentTrack.IsLive && snap.CurrentTrack.Kind == media.KindAudio && h.s.hasFFmpeg {
		return "radio-" + snap.CurrentTrack.SourceURL, "radio", snap.CurrentTrack.SourceURL, pcmDefaultRate, pcmDefaultChannels, true
	}
	return "", "", "", 0, 0, false
}

func (h *pcmSyncHub) subscribe() (*pcmClient, int, int, bool) {
	key, kind, srcURL, sr, ch, ok := h.currentSource()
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

	if !h.running || h.sourceKey != key {
		if h.cancel != nil {
			h.cancel()
		}
		ctx, cancel := context.WithCancel(context.Background())
		h.cancel = cancel
		h.running = true
		h.sourceKey = key
		h.sampleRate = sr
		h.channels = ch
		go h.runProducer(ctx, key, kind, srcURL, sr, ch)
	}

	c := &pcmClient{ch: make(chan []byte, 24)}
	h.clients[c] = struct{}{}
	return c, h.sampleRate, h.channels, true
}

func (h *pcmSyncHub) unsubscribe(c *pcmClient) {
	h.mu.Lock()
	if _, exists := h.clients[c]; !exists {
		h.mu.Unlock()
		return
	}
	delete(h.clients, c)
	close(c.ch)
	if len(h.clients) == 0 && h.running && !h.closed {
		if h.idleTimer != nil {
			h.idleTimer.Stop()
		}
		h.idleTimer = time.AfterFunc(pcmIdleGrace, func() {
			h.mu.Lock()
			if len(h.clients) == 0 && h.running {
				cancel := h.cancel
				h.cancel = nil
				h.running = false
				h.sourceKey = ""
				h.mu.Unlock()
				if cancel != nil {
					cancel()
				}
				return
			}
			h.mu.Unlock()
		})
	}
	h.mu.Unlock()
}

func (h *pcmSyncHub) broadcast(frame []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.ch <- frame:
		default:
			// Drop oldest frame for slow client so it stays near the live edge.
			select {
			case <-c.ch:
			default:
			}
			select {
			case c.ch <- frame:
			default:
			}
		}
	}
}

func (h *pcmSyncHub) runProducer(ctx context.Context, key, kind, srcURL string, sampleRate, channels int) {
	defer func() {
		h.mu.Lock()
		if h.sourceKey == key {
			h.running = false
			h.cancel = nil
			h.sourceKey = ""
		}
		h.mu.Unlock()
	}()

	bytesPerFrame := sampleRate * channels * 2 * pcmChunkMs / 1000
	if bytesPerFrame <= 0 {
		return
	}
	bytesPerMs := float64(sampleRate*channels*2) / 1000.0
	var nextPlayMs float64

	emitPCM := func(chunk []byte) {
		nowMs := float64(time.Now().UnixNano()) / 1e6
		if nextPlayMs == 0 || nextPlayMs < nowMs+60 || nextPlayMs > nowMs+1500 {
			nextPlayMs = nowMs + pcmLeadMs
		}
		frame := encodePCMFrame(uint64(nextPlayMs), uint32(sampleRate), chunk)
		h.broadcast(frame)
		nextPlayMs += float64(len(chunk)) / bytesPerMs
	}

	if kind == "sys-wav" && h.s.cfg.Broadcaster != nil {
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
					emitPCM(acc[:bytesPerFrame])
					acc = acc[bytesPerFrame:]
				}
			}
		}
	}

	var args []string
	var stdinReader io.ReadCloser
	if kind == "sys-mp3" && h.s.cfg.Broadcaster != nil {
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
	} else {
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
		emitPCM(buf)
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
		case frame, ok := <-client.ch:
			if !ok {
				return
			}
			if err := ws.WriteBinary(frame); err != nil {
				return
			}
		}
	}
}
