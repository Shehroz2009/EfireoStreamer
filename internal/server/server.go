package server

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"efireostreamer/internal/hls"
	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
	"efireostreamer/internal/sysaudio"
	"efireostreamer/internal/webrtcstream"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	tokenCookieName    = "efireostreamer_host_token"
	clientIDCookieName = "efireostreamer_client_id"
)

// Config holds HTTP server settings.
type Config struct {
	Engine                *player.Engine
	Broadcaster           *sysaudio.Broadcaster
	MediaHLS              *hls.MediaBroadcaster
	WebRTC                *webrtcstream.Hub
	StaticFS              fs.FS
	HostToken             string
	AllowLocalhostControl bool
	ForceTranscode        bool
	ChunkSeconds          float64
	Port                  int
	HTTPSPort             int
	CACertPEM             []byte
	UseTLS                bool
}

// Server exposes the viewer UI, host studio, SSE state stream, and media endpoints.
type Server struct {
	cfg           Config
	mux           *http.ServeMux
	hasFFmpeg     bool
	videoEncoder  string
	fileServer    http.Handler
	transcodes    *transcodeHub
	pcmHub        *pcmSyncHub
	pinGuard      *pinGuard
	coverCache    *coverCacheStore
	subtitleCache *subtitleCacheStore
	uploadMu      sync.Mutex
	uploadDir     string
}

// New creates a configured HTTP streaming server.
func New(cfg Config) *Server {
	if cfg.ChunkSeconds <= 0 {
		cfg.ChunkSeconds = defaultChunkSeconds
	}
	hasFFmpeg := sysaudio.HasFFmpeg()
	videoEncoder := "libx264"
	if hasFFmpeg {
		videoEncoder = detectVideoEncoder()
	}
	s := &Server{
		cfg:          cfg,
		mux:          http.NewServeMux(),
		hasFFmpeg:    hasFFmpeg,
		videoEncoder: videoEncoder,
		fileServer:   http.FileServer(http.FS(cfg.StaticFS)),
		transcodes:   newTranscodeHub(),
		// Brute-force protection: one wrong PIN entry blocks that IP for 5 seconds.
		pinGuard:      newPinGuard(1, 5*time.Second),
		coverCache:    newCoverCacheStore(32),
		subtitleCache: newSubtitleCacheStore(maxSubtitleCacheEntries),
	}
	s.pcmHub = newPCMSyncHub(s)
	s.registerRoutes()
	return s
}

// Close stops background shared transcoding processes, WebRTC hub, and removes temp uploads.
func (s *Server) Close() {
	if s.pcmHub != nil {
		s.pcmHub.Close()
	}
	if s.transcodes != nil {
		s.transcodes.Close()
	}
	if s.cfg.WebRTC != nil {
		s.cfg.WebRTC.Close()
	}
	s.uploadMu.Lock()
	dir := s.uploadDir
	s.uploadDir = ""
	s.uploadMu.Unlock()
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Control-Token, X-Client-Id")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/control", s.handleControlPage)
	s.mux.HandleFunc("/requests", s.handleRequestsPage)
	s.mux.Handle("/assets/", http.StripPrefix("/assets/", s.fileServer))
	s.mux.HandleFunc("/sw.js", s.handleServiceWorker)
	s.mux.HandleFunc("/manifest.webmanifest", s.handleManifest)
	s.mux.HandleFunc("/ca.crt", s.handleCACert)
	s.mux.HandleFunc("/ws", s.handleWebSocket)
	s.mux.HandleFunc("/ws/pcm", s.handlePCMSyncWS)

	s.mux.HandleFunc("/api/whoami", s.handleWhoAmI)
	s.mux.HandleFunc("/api/tls-check", s.handleTLSCheck)
	s.mux.HandleFunc("/api/time", s.handleTime)
	s.mux.HandleFunc("/api/qr", s.handleQR)
	s.mux.HandleFunc("/api/playlist.m3u", s.handleExportPlaylist)
	s.mux.HandleFunc("/api/subtitles/", s.handleSubtitles)
	s.mux.HandleFunc("/api/state", s.handleState)
	s.mux.HandleFunc("/api/events", s.handleEvents)
	s.mux.HandleFunc("/api/webrtc/offer", s.handleWebRTCOffer)
	s.mux.HandleFunc("/api/speedtest", s.handleSpeedtest)
	s.mux.HandleFunc("/api/media/", s.handleMedia)
	s.mux.HandleFunc("/api/client/metadata", s.handleClientMetadata)
	s.mux.HandleFunc("/api/client/name", s.handleClientName)
	s.mux.HandleFunc("/api/control/auth", s.handleControlAuth)
	s.mux.HandleFunc("/api/control/action", s.handleControlAction)
	s.mux.HandleFunc("/api/host/viewers", s.handleHostViewers)
	s.mux.HandleFunc("/api/host/viewers/permission", s.handleHostViewerPermission)
	s.mux.HandleFunc("/api/host/viewers/revoke-all", s.handleHostRevokeAll)
	s.mux.HandleFunc("/api/host/tokenless", s.handleHostTokenless)
	s.mux.HandleFunc("/api/requests", s.handleRequestVote)
	s.mux.HandleFunc("/api/host/requests", s.handleHostRequests)
	s.mux.HandleFunc("/api/host/media/add-url", s.handleHostAddURL)
	s.mux.HandleFunc("/api/host/media/upload", s.handleHostUpload)
	s.mux.HandleFunc("/api/host/media/add-path", s.handleHostAddPath)
	s.mux.HandleFunc("/api/host/media/remove", s.handleHostRemoveTrack)
	s.mux.HandleFunc("/api/host/fs/list", s.handleHostFSList)
	s.mux.HandleFunc("/api/cover/", s.handleCover)

	s.mux.HandleFunc("/stream/live.mp3", s.handleLiveMP3)
	s.mux.HandleFunc("/stream/live.wav", s.handleLiveWAV)
	s.mux.HandleFunc("/audio", s.handleLiveAudioAlias)
	s.mux.HandleFunc("/stream/hls/", s.handleLiveHLS)
	s.mux.HandleFunc("/hls/", s.handleLiveHLS)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Get("view") != "1" && s.canAccessControlPage(r) {
		target := "/control"
		if qToken := r.URL.Query().Get("token"); qToken != "" && s.validToken(qToken) {
			target = "/control?token=" + qToken
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	s.serveEmbeddedHTML(w, "index.html")
}

func (s *Server) handleControlPage(w http.ResponseWriter, r *http.Request) {
	// If valid token passed in query string, store as HttpOnly cookie for smooth API calls
	if qToken := r.URL.Query().Get("token"); qToken != "" && s.validToken(qToken) {
		http.SetCookie(w, &http.Cookie{
			Name:     tokenCookieName,
			Value:    qToken,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400 * 7,
		})
	}
	s.serveEmbeddedHTML(w, "index.html")
}

func (s *Server) handleRequestsPage(w http.ResponseWriter, r *http.Request) {
	if qToken := r.URL.Query().Get("token"); qToken != "" && s.validToken(qToken) {
		http.SetCookie(w, &http.Cookie{
			Name:     tokenCookieName,
			Value:    qToken,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400 * 7,
		})
	}
	s.serveEmbeddedHTML(w, "requests.html")
}

func (s *Server) handleWebRTCOffer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.cfg.WebRTC == nil || !s.hasFFmpeg {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "WebRTC отключён или FFmpeg не найден"})
		return
	}
	var req struct {
		Type string `json:"type"`
		SDP  string `json:"sdp"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	answerSDP, err := s.cfg.WebRTC.HandleOffer(req.SDP)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"type": "answer",
		"sdp":  answerSDP,
	})
}

// handleTime returns sub-millisecond server epoch time for NTP-style client clock sync.
func (s *Server) handleTime(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	writeJSON(w, http.StatusOK, map[string]float64{
		"serverTimeMs": float64(time.Now().UnixNano()) / 1e6,
	})
}

// handleQR renders a crisp offline SVG QR code for the given text query parameter.
func (s *Server) handleQR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	text := strings.TrimSpace(r.URL.Query().Get("text"))
	if text == "" || len(text) > 512 {
		http.Error(w, "invalid text parameter", http.StatusBadRequest)
		return
	}
	q, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		http.Error(w, "failed to generate QR code", http.StatusInternalServerError)
		return
	}
	bitmap := q.Bitmap()
	size := len(bitmap)
	var path strings.Builder
	for y, row := range bitmap {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, size, size)
	fmt.Fprintf(&svg, `<rect width="%d" height="%d" fill="#ffffff"/>`, size, size)
	fmt.Fprintf(&svg, `<path d="%s" fill="#111111"/>`, path.String())
	svg.WriteString(`</svg>`)

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(svg.String()))
}

var speedtestBuf = make([]byte, 64*1024)

// handleSpeedtest streams N deterministic bytes so clients can measure LAN bandwidth on startup.
func (s *Server) handleSpeedtest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	total := 512 * 1024
	if raw := r.URL.Query().Get("bytes"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			total = n
		}
	}
	if total < 64*1024 {
		total = 64 * 1024
	}
	if total > 2*1024*1024 {
		total = 2 * 1024 * 1024
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(total))
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	rem := total
	for rem > 0 {
		chunk := len(speedtestBuf)
		if rem < chunk {
			chunk = rem
		}
		if _, err := w.Write(speedtestBuf[:chunk]); err != nil {
			return
		}
		rem -= chunk
	}
}

// handleServiceWorker serves the PWA service worker from the root scope.
func (s *Server) handleServiceWorker(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.cfg.StaticFS, "sw.js")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Service-Worker-Allowed", "/")
	_, _ = w.Write(data)
}

// handleManifest serves the PWA web app manifest.
func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.cfg.StaticFS, "manifest.webmanifest")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

func (s *Server) serveEmbeddedHTML(w http.ResponseWriter, name string) {
	data, err := fs.ReadFile(s.cfg.StaticFS, name)
	if err != nil {
		http.Error(w, "UI assets not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

func (s *Server) validToken(candidate string) bool {
	if s.cfg.HostToken == "" || candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(s.cfg.HostToken)) == 1
}

func (s *Server) isHostAuthorized(r *http.Request) bool {
	if s.validToken(r.Header.Get("X-Control-Token")) {
		return true
	}
	if s.validToken(r.URL.Query().Get("token")) {
		return true
	}
	if c, err := r.Cookie(tokenCookieName); err == nil && s.validToken(c.Value) {
		return true
	}
	if s.cfg.AllowLocalhostControl && IsLocalMachineRemoteAddr(r.RemoteAddr) {
		return true
	}
	return false
}

func (s *Server) extractClientID(r *http.Request) string {
	id := strings.TrimSpace(r.Header.Get("X-Client-Id"))
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("clientId"))
	}
	if id == "" {
		if c, err := r.Cookie(clientIDCookieName); err == nil {
			id = strings.TrimSpace(c.Value)
		}
	}
	if len(id) > 64 {
		id = id[:64]
	}
	return id
}

func (s *Server) canControlPlayback(r *http.Request) bool {
	if s.isHostAuthorized(r) {
		return true
	}
	return s.cfg.Engine.CanViewerControl(s.extractClientID(r))
}

func (s *Server) canAccessControlPage(r *http.Request) bool {
	if s.isHostAuthorized(r) {
		return true
	}
	return s.cfg.Engine.TokenlessGranted() && s.cfg.Engine.CanViewerControl(s.extractClientID(r))
}

func (s *Server) handleCACert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if len(s.cfg.CACertPEM) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="efireostreamer-ca.crt"`)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Length", strconv.Itoa(len(s.cfg.CACertPEM)))
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(s.cfg.CACertPEM)
}

func (s *Server) handleTLSCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":  true,
		"tls": r.TLS != nil,
	})
}

func (s *Server) handleWhoAmI(w http.ResponseWriter, r *http.Request) {
	isHost := s.isHostAuthorized(r)
	clientID := s.extractClientID(r)
	canControl := isHost || s.cfg.Engine.CanViewerControl(clientID)
	tokenlessGranted := s.cfg.Engine.TokenlessGranted()
	canOpenControl := isHost || (canControl && tokenlessGranted)
	snap := s.cfg.Engine.Snapshot()
	activeScheme := "http"
	activePort := s.cfg.Port
	if r.TLS != nil && s.cfg.HTTPSPort > 0 {
		activeScheme = "https"
		activePort = s.cfg.HTTPSPort
	}
	resp := map[string]any{
		"isHost":           isHost,
		"canControl":       canControl,
		"tokenlessGranted": tokenlessGranted,
		"canOpenControl":   canOpenControl,
		"hasFFmpeg":        s.hasFFmpeg,
		"videoEncoder":     s.videoEncoder,
		"webrtcEnabled":    s.cfg.WebRTC != nil && s.hasFFmpeg,
		"mediaHlsEnabled":  snap.MediaHLSEnabled,
		"httpPort":         s.cfg.Port,
		"httpLanUrls":      FormatLANURLsScheme("http", s.cfg.Port),
		"httpsPort":        s.cfg.HTTPSPort,
		"caAvailable":      len(s.cfg.CACertPEM) > 0,
		"isTLS":            r.TLS != nil,
		"lanUrls":          FormatLANURLsScheme(activeScheme, activePort),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.cfg.Engine.Snapshot())
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	isHost := s.isHostAuthorized(r)
	isHostRole := r.URL.Query().Get("role") == "host" && isHost
	clientID := s.extractClientID(r)
	if !isHostRole {
		if clientID == "" {
			clientID = "anon-" + GenerateToken(6)
		}
		name := r.URL.Query().Get("name")
		s.cfg.Engine.RegisterViewer(clientID, ClientIP(r.RemoteAddr), SummarizeDevice(r.UserAgent()), name)
		defer s.cfg.Engine.UnregisterViewer(clientID)
	}

	ch := s.cfg.Engine.Subscribe()
	defer s.cfg.Engine.Unsubscribe(ch)

	sendEvent := func(eventName string, v any) bool {
		payload, err := json.Marshal(v)
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, payload); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	if !sendEvent("state", s.cfg.Engine.Snapshot()) {
		return
	}

	lastCanControl := isHost || s.cfg.Engine.CanViewerControl(clientID)
	lastTokenless := s.cfg.Engine.TokenlessGranted()
	if !sendEvent("permissions", map[string]any{
		"canControl":       lastCanControl,
		"isHost":           isHost,
		"tokenlessGranted": lastTokenless,
	}) {
		return
	}

	lastViewerVersion := s.cfg.Engine.ViewerVersion()
	if isHostRole {
		if !sendEvent("viewers", s.cfg.Engine.ListViewers()) {
			return
		}
	}

	keepalive := time.NewTicker(5 * time.Second)
	defer keepalive.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case snap, ok := <-ch:
			if !ok {
				return
			}
			if !sendEvent("state", snap) {
				return
			}
			curCanControl := isHost || s.cfg.Engine.CanViewerControl(clientID)
			curTokenless := snap.TokenlessGranted
			if curCanControl != lastCanControl || curTokenless != lastTokenless {
				lastCanControl = curCanControl
				lastTokenless = curTokenless
				if !sendEvent("permissions", map[string]any{
					"canControl":       curCanControl,
					"isHost":           isHost,
					"tokenlessGranted": curTokenless,
				}) {
					return
				}
			}
			if isHostRole {
				curVV := s.cfg.Engine.ViewerVersion()
				if curVV != lastViewerVersion {
					lastViewerVersion = curVV
					if !sendEvent("viewers", s.cfg.Engine.ListViewers()) {
						return
					}
				}
			}
		case <-keepalive.C:
			if !sendEvent("ping", map[string]any{"serverTimeMs": time.Now().UnixMilli()}) {
				return
			}
		}
	}
}

const (
	defaultChunkSeconds  float64 = 5.0
	minAudioChunkBytes   int64   = 128 * 1024       // 128 KB floor for audio headers
	minVideoChunkBytes   int64   = 1024 * 1024      // 1 MB floor for video GOP/headers
	fallbackAudioChunk   int64   = 256 * 1024       // fallback when audio duration is unknown
	fallbackVideoChunk   int64   = 8 * 1024 * 1024  // 8 MB fallback for HD/4K video until duration is known
	maxChunkBytesCeiling int64   = 64 * 1024 * 1024 // 64 MB safety ceiling (~100 Mbps 4K UHD for 5s)
)

// computeChunkBytes returns the byte size corresponding to chunkSeconds of playback for this track.
func computeChunkBytes(track media.Track, fileSize int64, chunkSeconds float64) int64 {
	if chunkSeconds <= 0 {
		chunkSeconds = defaultChunkSeconds
	}
	if track.Duration > 0 && fileSize > 0 {
		bytesPerSec := float64(fileSize) / track.Duration
		chunk := int64(math.Ceil(bytesPerSec * chunkSeconds))
		floor := minAudioChunkBytes
		if track.Kind == media.KindVideo {
			floor = minVideoChunkBytes
		}
		if chunk < floor {
			chunk = floor
		}
		if chunk > maxChunkBytesCeiling {
			chunk = maxChunkBytesCeiling
		}
		return chunk
	}
	if track.Kind == media.KindVideo {
		return fallbackVideoChunk
	}
	return fallbackAudioChunk
}

func (s *Server) handleMedia(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/media/")
	idStr = strings.Trim(idStr, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid track id", http.StatusBadRequest)
		return
	}

	track, ok := s.cfg.Engine.TrackByID(id)
	if !ok {
		http.NotFound(w, r)
		return
	}

	qParam := strings.TrimSpace(r.URL.Query().Get("quality"))
	quality := s.cfg.Engine.Snapshot().Quality
	if parsed, ok := player.ParseQuality(qParam); ok {
		quality = parsed
	}

	if track.IsRemote() {
		resolvedURL := track.SourceURL
		if track.IsYouTube {
			var rerr error
			resolvedURL, rerr = media.ResolveYouTubeStreamURL(track.SourceURL, quality == player.QualityAudio)
			if rerr != nil {
				http.Error(w, fmt.Sprintf("failed to resolve YouTube URL: %v", rerr), http.StatusBadGateway)
				return
			}
			// Pre-warm the next YouTube item in play order so switching is instant.
			snap := s.cfg.Engine.Snapshot()
			if snap.CurrentTrack != nil && snap.CurrentTrack.ID == track.ID && snap.Cursor+1 < len(snap.Queue) {
				next := snap.Queue[snap.Cursor+1]
				if next.IsYouTube {
					go media.PrewarmYouTubeStreamURL(next.SourceURL, quality == player.QualityAudio)
				}
			}
		}
		if s.hasFFmpeg {
			startSec, _ := strconv.ParseFloat(r.URL.Query().Get("start"), 64)
			if startSec < 0 || track.IsLive {
				startSec = 0
			}
			effTrack := track
			effTrack.Path = resolvedURL
			if err := s.transcodes.ServeWithEncoder(w, r, effTrack, startSec, quality, s.videoEncoder); err != nil {
				if s.videoEncoder != "libx264" {
					if err2 := s.transcodes.ServeWithEncoder(w, r, effTrack, startSec, quality, "libx264"); err2 == nil {
						return
					}
				}
				s.proxyRemoteStream(w, r, resolvedURL, track.MimeType)
			}
			return
		}
		s.proxyRemoteStream(w, r, resolvedURL, track.MimeType)
		return
	}

	wantTranscode := (track.NeedsTranscode || s.cfg.ForceTranscode || r.URL.Query().Get("transcode") == "1" || quality != player.QualityOriginal) && s.hasFFmpeg
	if wantTranscode {
		startSec, _ := strconv.ParseFloat(r.URL.Query().Get("start"), 64)
		if startSec < 0 {
			startSec = 0
		}
		s.streamTranscodedTrack(w, r, track, startSec, quality)
		return
	}

	f, err := os.Open(track.Path)
	if err != nil {
		http.Error(w, "failed to open media file", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		http.Error(w, "failed to stat media file", http.StatusInternalServerError)
		return
	}

	maxChunk := computeChunkBytes(track, info.Size(), s.cfg.ChunkSeconds)
	serveStreamingRange(w, r, f, info.Size(), track.MimeType, maxChunk)
}

// serveStreamingRange streams media in small capped HTTP 206 chunks with no browser caching.
func serveStreamingRange(w http.ResponseWriter, r *http.Request, f *os.File, size int64, mimeType string, maxChunk int64) {
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	if size <= 0 {
		w.Header().Set("Content-Length", "0")
		w.WriteHeader(http.StatusOK)
		return
	}

	rangeHdr := strings.TrimSpace(r.Header.Get("Range"))
	if rangeHdr == "" {
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = io.Copy(w, f)
		}
		return
	}

	start, end, ok := parseSingleByteRange(rangeHdr, size, maxChunk)
	if !ok {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
		http.Error(w, "invalid range", http.StatusRequestedRangeNotSatisfiable)
		return
	}
	sendByteRange(w, r, f, start, end, size)
}

func parseSingleByteRange(rangeHdr string, size, maxChunk int64) (int64, int64, bool) {
	if !strings.HasPrefix(rangeHdr, "bytes=") {
		return 0, 0, false
	}
	spec := strings.TrimPrefix(rangeHdr, "bytes=")
	if comma := strings.IndexByte(spec, ','); comma >= 0 {
		spec = spec[:comma]
	}
	spec = strings.TrimSpace(spec)
	startStr, endStr, hasDash := strings.Cut(spec, "-")
	if !hasDash {
		return 0, 0, false
	}

	var start, end int64
	if startStr == "" {
		// Suffix range: bytes=-N (e.g. MP4 moov atom at EOF)
		suffixLen, err := strconv.ParseInt(strings.TrimSpace(endStr), 10, 64)
		if err != nil || suffixLen <= 0 {
			return 0, 0, false
		}
		if suffixLen > size {
			suffixLen = size
		}
		start = size - suffixLen
		end = size - 1
	} else {
		var err error
		start, err = strconv.ParseInt(strings.TrimSpace(startStr), 10, 64)
		if err != nil || start < 0 || start >= size {
			return 0, 0, false
		}
		if strings.TrimSpace(endStr) == "" {
			end = min(size-1, start+maxChunk-1)
		} else {
			end, err = strconv.ParseInt(strings.TrimSpace(endStr), 10, 64)
			if err != nil || end < start {
				return 0, 0, false
			}
			if end >= size {
				end = size - 1
			}
		}
	}

	// Cap maximum chunk size per request so the browser cannot pre-buffer whole files
	if maxChunk > 0 && end-start+1 > maxChunk {
		end = start + maxChunk - 1
	}
	return start, end, true
}

func sendByteRange(w http.ResponseWriter, r *http.Request, f *os.File, start, end, size int64) {
	length := end - start + 1
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
	w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
	w.WriteHeader(http.StatusPartialContent)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return
	}
	_, _ = io.CopyN(w, f, length)
}

func (s *Server) proxyRemoteStream(w http.ResponseWriter, r *http.Request, targetURL, fallbackMime string) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL, nil)
	if err != nil {
		http.Error(w, "invalid remote stream URL", http.StatusBadGateway)
		return
	}
	req.Header.Set("User-Agent", media.BrowserUserAgent)
	req.Header.Set("Icy-MetaData", "0")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "failed to fetch remote stream", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	ctype := resp.Header.Get("Content-Type")
	if ctype == "" {
		ctype = fallbackMime
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	_, _ = io.Copy(w, resp.Body)
}

// buildTranscodeArgs constructs fast, high-efficiency libx264 FFmpeg arguments for a target quality preset.
func buildTranscodeArgs(track media.Track, startSec float64, quality player.Quality) ([]string, string) {
	return buildTranscodeArgsForEncoder(track, startSec, quality, "libx264")
}

// buildTranscodeArgsForEncoder builds FFmpeg arguments using the requested video encoder
// (hardware NVENC/QSV/AMF/VideoToolbox or software libx264).
func buildTranscodeArgsForEncoder(track media.Track, startSec float64, quality player.Quality, videoEncoder string) ([]string, string) {
	args := []string{"-hide_banner", "-loglevel", "error"}
	isRemote := media.IsRemoteURL(track.Path)
	if isRemote {
		args = append(args,
			"-user_agent", media.BrowserUserAgent,
			"-reconnect", "1",
			"-reconnect_streamed", "1",
			"-reconnect_on_network_error", "1",
			"-reconnect_delay_max", "5",
		)
	}
	if track.IsLive || (isRemote && (track.Kind == media.KindAudio || quality == player.QualityAudio)) {
		args = append(args,
			"-probesize", "32768",
			"-analyzeduration", "1000000",
			"-fflags", "+nobuffer",
		)
	}
	if !track.IsLive && startSec > 0.5 {
		args = append(args, "-accurate_seek", "-ss", fmt.Sprintf("%.2f", startSec))
	}
	args = append(args, "-i", track.Path)

	if track.Kind == media.KindAudio || quality == player.QualityAudio {
		audioBitrate := "192k"
		switch quality {
		case player.Quality720p:
			audioBitrate = "128k"
		case player.Quality480p, player.QualityAudio:
			audioBitrate = "96k"
		case player.Quality360p:
			audioBitrate = "64k"
		}
		args = append(args,
			"-vn",
			"-ac", "2",
			"-c:a", "libmp3lame",
			"-b:a", audioBitrate,
			"-flush_packets", "1",
			"-f", "mp3", "pipe:1",
		)
		return args, "audio/mpeg"
	}

	crfVal := "20"
	vtQ := "75"
	maxrate := ""
	bufsize := ""
	scaleFilter := ""
	fps := ""
	audioBitrate := "192k"
	switch quality {
	case player.Quality720p:
		scaleFilter = "scale=-2:'min(720,ih)':flags=lanczos"
		fps = "30"
		crfVal = "22"
		vtQ = "65"
		maxrate = "2800k"
		bufsize = "5600k"
		audioBitrate = "128k"
	case player.Quality480p:
		scaleFilter = "scale=-2:'min(480,ih)':flags=lanczos"
		fps = "30"
		crfVal = "23"
		vtQ = "60"
		maxrate = "1400k"
		bufsize = "2800k"
		audioBitrate = "96k"
	case player.Quality360p:
		scaleFilter = "scale=-2:'min(360,ih)':flags=lanczos"
		fps = "25"
		crfVal = "24"
		vtQ = "55"
		maxrate = "750k"
		bufsize = "1500k"
		audioBitrate = "64k"
	}

	switch videoEncoder {
	case "h264_nvenc":
		args = append(args, "-c:v", "h264_nvenc", "-preset", "p4", "-rc", "vbr", "-cq", crfVal, "-b:v", "0", "-pix_fmt", "yuv420p", "-g", "60")
	case "h264_qsv":
		args = append(args, "-c:v", "h264_qsv", "-preset", "veryfast", "-global_quality", crfVal, "-pix_fmt", "nv12", "-g", "60")
	case "h264_amf":
		args = append(args, "-c:v", "h264_amf", "-quality", "balanced", "-rc", "cqp", "-qp_i", crfVal, "-qp_p", crfVal, "-pix_fmt", "yuv420p", "-g", "60")
	case "h264_videotoolbox":
		args = append(args, "-c:v", "h264_videotoolbox", "-q:v", vtQ, "-pix_fmt", "yuv420p", "-g", "60")
	default:
		// Software libx264: high-efficiency CRF-capped VBR (avoids macroblocking while staying real-time).
		args = append(args,
			"-c:v", "libx264",
			"-preset", "veryfast",
			"-profile:v", "high",
			"-level", "4.0",
			"-pix_fmt", "yuv420p",
			"-g", "60",
			"-keyint_min", "30",
			"-crf", crfVal,
		)
	}

	if scaleFilter != "" {
		args = append(args, "-vf", scaleFilter)
	}
	if fps != "" {
		args = append(args, "-r", fps)
	}
	if maxrate != "" && bufsize != "" {
		args = append(args, "-maxrate", maxrate, "-bufsize", bufsize)
	}

	args = append(args,
		"-c:a", "aac", "-ac", "2", "-b:a", audioBitrate,
		"-movflags", "frag_keyframe+empty_moov+default_base_moof",
		"-f", "mp4", "pipe:1",
	)
	return args, "video/mp4"
}

func (s *Server) streamTranscodedTrack(w http.ResponseWriter, r *http.Request, track media.Track, startSec float64, quality player.Quality) {
	if err := s.transcodes.ServeWithEncoder(w, r, track, startSec, quality, s.videoEncoder); err != nil {
		if s.videoEncoder != "libx264" {
			if err2 := s.transcodes.ServeWithEncoder(w, r, track, startSec, quality, "libx264"); err2 == nil {
				return
			}
		}
		http.Error(w, "failed to launch shared ffmpeg transcode", http.StatusInternalServerError)
	}
}

// handleExportPlaylist exports the active queue as a UTF-8 .m3u playlist.
func (s *Server) handleExportPlaylist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	snap := s.cfg.Engine.Snapshot()
	var sb strings.Builder
	sb.WriteString("#EXTM3U\n")
	for _, t := range snap.Queue {
		target := t.Path
		if t.IsRemote() {
			target = t.SourceURL
		}
		if strings.TrimSpace(target) == "" {
			continue
		}
		dur := int(math.Round(t.Duration))
		if dur <= 0 {
			dur = -1
		}
		label := strings.TrimSpace(t.Title)
		if label == "" {
			label = strings.TrimSpace(t.FileName)
		}
		if artist := strings.TrimSpace(t.Artist); artist != "" && label != "" && !strings.Contains(strings.ToLower(label), strings.ToLower(artist)) {
			label = artist + " - " + label
		}
		fmt.Fprintf(&sb, "#EXTINF:%d,%s\n%s\n", dur, label, target)
	}
	w.Header().Set("Content-Type", "audio/x-mpegurl; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="efireostreamer-playlist.m3u"`)
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write([]byte(sb.String()))
}

func (s *Server) handleLiveAudioAlias(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Broadcaster == nil {
		http.Error(w, "system audio stream is not active", http.StatusNotFound)
		return
	}
	if s.cfg.Broadcaster.StreamFormat() == sysaudio.FormatWAV {
		s.handleLiveWAV(w, r)
		return
	}
	s.handleLiveMP3(w, r)
}

func (s *Server) handleLiveWAV(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Broadcaster == nil {
		http.Error(w, "system audio stream is not active", http.StatusNotFound)
		return
	}
	hdr := s.cfg.Broadcaster.WAVHeader()
	if len(hdr) == 0 {
		http.Error(w, "live WAV stream is not active (server is outputting MP3)", http.StatusNotFound)
		return
	}
	s.streamLiveAudio(w, r, "audio/wav", hdr)
}

func (s *Server) handleLiveMP3(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Broadcaster == nil {
		http.Error(w, "system audio stream is not active", http.StatusNotFound)
		return
	}
	s.streamLiveAudio(w, r, "audio/mpeg", nil)
}

func (s *Server) streamLiveAudio(w http.ResponseWriter, r *http.Request, contentType string, preamble []byte) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Connection", "keep-alive")

	if len(preamble) > 0 {
		if _, err := w.Write(preamble); err != nil {
			return
		}
		flusher.Flush()
	}

	ch := s.cfg.Broadcaster.Subscribe()
	defer s.cfg.Broadcaster.Unsubscribe(ch)

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case chunk, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(chunk); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleLiveHLS(w http.ResponseWriter, r *http.Request) {
	hlsDir := ""
	if s.cfg.Broadcaster != nil && s.cfg.Broadcaster.HLSDir() != "" {
		hlsDir = s.cfg.Broadcaster.HLSDir()
	} else if s.cfg.MediaHLS != nil && s.cfg.MediaHLS.Dir() != "" {
		hlsDir = s.cfg.MediaHLS.Dir()
	}
	if hlsDir == "" {
		http.NotFound(w, r)
		return
	}

	name := r.URL.Path
	switch {
	case strings.HasPrefix(name, "/stream/hls/"):
		name = strings.TrimPrefix(name, "/stream/hls/")
	case strings.HasPrefix(name, "/hls/"):
		name = strings.TrimPrefix(name, "/hls/")
	}
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
		http.Error(w, "invalid hls path", http.StatusBadRequest)
		return
	}
	fullPath := filepath.Join(hlsDir, name)

	// Wait briefly for live.m3u8 right after startup or track switch
	if strings.HasSuffix(name, ".m3u8") {
		deadline := time.Now().Add(4 * time.Second)
		for {
			if _, err := os.Stat(fullPath); err == nil {
				break
			}
			if time.Now().After(deadline) {
				break
			}
			select {
			case <-r.Context().Done():
				return
			case <-time.After(150 * time.Millisecond):
			}
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	} else if strings.HasSuffix(name, ".ts") {
		w.Header().Set("Content-Type", "video/mp2t")
		w.Header().Set("Cache-Control", "public, max-age=10")
	}
	http.ServeFile(w, r, fullPath)
}

func (s *Server) handleClientMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		TrackID  int     `json:"trackId"`
		Duration float64 `json:"duration"`
		Ended    bool    `json:"ended"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if payload.Duration > 0 {
		s.cfg.Engine.ReportTrackDuration(payload.TrackID, payload.Duration)
	}
	if payload.Ended {
		s.cfg.Engine.ReportTrackEnded(payload.TrackID)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleControlAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ipKey := ClientIP(r.RemoteAddr)
	if !s.pinGuard.allowed(ipKey) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error": "Слишком много попыток. Ввод заблокирован на 5 секунд.",
		})
		return
	}
	var payload struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if !s.validToken(strings.TrimSpace(payload.Token)) {
		blockFor := s.pinGuard.failure(ipKey)
		msg := "Неверный PIN управления"
		if blockFor > 0 {
			msg = "Неверный PIN. Ввод заблокирован на 5 секунд."
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": msg})
		return
	}
	s.pinGuard.success(ipKey)
	http.SetCookie(w, &http.Cookie{
		Name:     tokenCookieName,
		Value:    strings.TrimSpace(payload.Token),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 7,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "isHost": true})
}

type controlActionReq struct {
	Action   string  `json:"action"`
	Position float64 `json:"position"`
	Delta    float64 `json:"delta"`
	TrackID  int     `json:"trackId"`
	Enabled  *bool   `json:"enabled"`
	Mode     string  `json:"mode"`
	Rate     float64 `json:"rate"`
	Volume   *int    `json:"volume"`
	Quality  string  `json:"quality"`
}

func (s *Server) applyControlAction(req controlActionReq) (player.Snapshot, string) {
	var snap player.Snapshot
	switch req.Action {
	case "play":
		snap = s.cfg.Engine.Play()
	case "pause":
		snap = s.cfg.Engine.Pause()
	case "toggle":
		snap = s.cfg.Engine.TogglePlay()
	case "next":
		snap = s.cfg.Engine.Next()
	case "prev":
		snap = s.cfg.Engine.Prev()
	case "restart":
		snap = s.cfg.Engine.Restart()
	case "seek":
		snap = s.cfg.Engine.Seek(req.Position)
	case "seek_by":
		snap = s.cfg.Engine.SeekBy(req.Delta)
	case "select":
		snap = s.cfg.Engine.SelectTrack(req.TrackID)
	case "shuffle":
		if req.Enabled != nil {
			snap = s.cfg.Engine.SetShuffle(*req.Enabled)
		} else {
			snap = s.cfg.Engine.ToggleShuffle()
		}
	case "repeat":
		if req.Mode != "" {
			snap = s.cfg.Engine.SetRepeat(player.RepeatMode(req.Mode))
		} else {
			snap = s.cfg.Engine.CycleRepeat()
		}
	case "rate":
		snap = s.cfg.Engine.SetRate(req.Rate)
	case "volume":
		if req.Volume != nil {
			snap = s.cfg.Engine.SetVolume(*req.Volume)
		} else {
			snap = s.cfg.Engine.Snapshot()
		}
	case "volume_by":
		snap = s.cfg.Engine.AdjustVolume(int(req.Delta))
	case "mute":
		if req.Enabled != nil {
			snap = s.cfg.Engine.SetMuted(*req.Enabled)
		} else {
			snap = s.cfg.Engine.ToggleMute()
		}
	case "quality":
		if req.Quality != "" {
			if q, ok := player.ParseQuality(req.Quality); ok {
				snap = s.cfg.Engine.SetQuality(q)
			} else {
				return snap, "invalid quality preset"
			}
		} else {
			snap = s.cfg.Engine.CycleQuality()
		}
	default:
		return snap, "unknown action"
	}

	if s.cfg.Broadcaster != nil {
		s.cfg.Broadcaster.SetPaused(!snap.Playing || snap.Muted)
	}
	return snap, ""
}

func (s *Server) handleControlAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.canControlPlayback(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Нет доступа к управлению эфиром"})
		return
	}

	var req controlActionReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	snap, errMsg := s.applyControlAction(req)
	if errMsg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": errMsg})
		return
	}

	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleClientName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		ClientID string `json:"clientId"`
		Name     string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	cid := strings.TrimSpace(payload.ClientID)
	if cid == "" {
		cid = s.extractClientID(r)
	}
	if cid == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "clientId required"})
		return
	}
	s.cfg.Engine.SetViewerName(cid, payload.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleHostViewers(w http.ResponseWriter, r *http.Request) {
	if !s.isHostAuthorized(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Доступно только хосту сервера"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"viewers": s.cfg.Engine.ListViewers(),
	})
}

func (s *Server) handleHostViewerPermission(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.isHostAuthorized(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Доступно только хосту сервера"})
		return
	}
	var payload struct {
		ClientID string `json:"clientId"`
		Allow    bool   `json:"allow"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(payload.ClientID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "clientId required"})
		return
	}
	s.cfg.Engine.SetViewerControl(payload.ClientID, payload.Allow)
	writeJSON(w, http.StatusOK, map[string]any{
		"viewers": s.cfg.Engine.ListViewers(),
	})
}

func (s *Server) handleHostRevokeAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.isHostAuthorized(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Доступно только хосту сервера"})
		return
	}
	revoked := s.cfg.Engine.RevokeAllViewers()
	writeJSON(w, http.StatusOK, map[string]any{
		"revoked": revoked,
		"viewers": s.cfg.Engine.ListViewers(),
	})
}

func (s *Server) handleHostTokenless(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.isHostAuthorized(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Доступно только хосту сервера"})
		return
	}
	var payload struct {
		Enabled *bool `json:"enabled"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload)
	}
	var snap player.Snapshot
	if payload.Enabled != nil {
		snap = s.cfg.Engine.SetTokenlessGranted(*payload.Enabled)
	} else {
		snap = s.cfg.Engine.ToggleTokenlessGranted()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tokenlessGranted": snap.TokenlessGranted,
	})
}

// handleRequestVote lets any viewer list requests (GET) or cast/toggle a like/dislike vote (POST).
func (s *Server) handleRequestVote(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		clientID := s.extractClientID(r)
		snap := s.cfg.Engine.Snapshot()
		writeJSON(w, http.StatusOK, map[string]any{
			"requests":  snap.Requests,
			"myVotes":   s.cfg.Engine.ClientVotes(clientID),
			"viewers":   snap.Viewers,
			"canManage": s.canControlPlayback(r),
		})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var payload struct {
		TrackID int  `json:"trackId"`
		Vote    *int `json:"vote"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	clientID := s.extractClientID(r)
	if clientID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "clientId required"})
		return
	}
	voteVal := 1
	if payload.Vote != nil {
		voteVal = *payload.Vote
	}
	snap, ok := s.cfg.Engine.CastRequestVote(clientID, payload.TrackID, voteVal)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "track not found"})
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

// handleHostRequests lets the host or granted viewers manage track requests.
func (s *Server) handleHostRequests(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.canControlPlayback(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Доступно только хосту и пользователям с правами управления"})
		return
	}
	var payload struct {
		Action  string `json:"action"`
		TrackID int    `json:"trackId"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	switch payload.Action {
	case "enqueue":
		s.cfg.Engine.EnqueueRequestNext(payload.TrackID)
	case "approve":
		s.cfg.Engine.ApproveRequest(payload.TrackID)
	case "reject":
		s.cfg.Engine.ClearRequest(payload.TrackID)
	case "clear":
		s.cfg.Engine.ClearAllRequests()
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown action"})
		return
	}
	writeJSON(w, http.StatusOK, s.cfg.Engine.Snapshot())
}

func (s *Server) ensureUploadDir() (string, error) {
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	if s.uploadDir != "" {
		return s.uploadDir, nil
	}
	dir, err := os.MkdirTemp("", "efireostreamer-uploads-*")
	if err != nil {
		return "", err
	}
	s.uploadDir = dir
	return dir, nil
}

func (s *Server) handleHostAddURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.canControlPlayback(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Нет доступа к управлению эфиром"})
		return
	}
	var payload struct {
		URL     string `json:"url"`
		Title   string `json:"title"`
		PlayNow bool   `json:"playNow"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	tracks, err := media.LoadRemoteInput(payload.URL, payload.Title)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	snap, added := s.cfg.Engine.AppendTracks(tracks, payload.PlayNow)
	writeJSON(w, http.StatusOK, map[string]any{
		"added": len(added),
		"state": snap,
	})
}

func (s *Server) handleHostUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.canControlPlayback(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Нет доступа к управлению эфиром"})
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "не удалось разобрать загруженные файлы"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "файлы не выбраны"})
		return
	}
	dir, err := s.ensureUploadDir()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось создать папку загрузок"})
		return
	}

	useProbe := media.HasFFprobe()
	var tracks []media.Track
	for _, fh := range files {
		base := filepath.Base(fh.Filename)
		ext := filepath.Ext(base)
		if _, _, _, ok := media.ClassifyExtension(ext); !ok {
			continue
		}
		src, err := fh.Open()
		if err != nil {
			continue
		}
		destPath := filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), base))
		dst, err := os.Create(destPath)
		if err != nil {
			_ = src.Close()
			continue
		}
		_, copyErr := io.Copy(dst, src)
		_ = src.Close()
		_ = dst.Close()
		if copyErr != nil {
			_ = os.Remove(destPath)
			continue
		}
		if tr, ok := media.ProbeTrack(0, destPath, useProbe); ok {
			tr.FileName = base
			if tr.Title == "" || strings.HasPrefix(tr.Title, filepath.Base(destPath[:len(destPath)-len(ext)])) {
				tr.Title = strings.TrimSuffix(base, ext)
			}
			tracks = append(tracks, tr)
		}
	}
	if len(tracks) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "не найдено поддерживаемых аудио/видео файлов"})
		return
	}
	playNow := r.FormValue("playNow") == "1" || strings.EqualFold(r.FormValue("playNow"), "true")
	snap, added := s.cfg.Engine.AppendTracks(tracks, playNow)
	writeJSON(w, http.StatusOK, map[string]any{
		"added": len(added),
		"state": snap,
	})
}

type fsEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	Kind  string `json:"kind,omitempty"` // "audio" | "video" | "playlist"
	Size  int64  `json:"size,omitempty"`
}

func isPlaylistFileExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".m3u", ".m3u8", ".pls", ".json", ".txt":
		return true
	}
	return false
}

func buildFSShortcuts() []fsEntry {
	var shortcuts []fsEntry
	seen := make(map[string]bool)
	addIfDir := func(name, p string) {
		if p == "" {
			return
		}
		clean := filepath.Clean(p)
		if seen[clean] {
			return
		}
		if info, err := os.Stat(clean); err == nil && info.IsDir() {
			seen[clean] = true
			shortcuts = append(shortcuts, fsEntry{Name: name, Path: clean, IsDir: true})
		}
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		addIfDir("Домашняя", home)
		addIfDir("Desktop", filepath.Join(home, "Desktop"))
		addIfDir("Downloads", filepath.Join(home, "Downloads"))
		addIfDir("Music", filepath.Join(home, "Music"))
		addIfDir("Videos", filepath.Join(home, "Videos"))
		addIfDir("storage (Termux)", filepath.Join(home, "storage"))
	}
	if runtime.GOOS == "windows" {
		for letter := 'A'; letter <= 'Z'; letter++ {
			root := string(letter) + `:\`
			addIfDir(root, root)
		}
	} else {
		addIfDir("/sdcard", "/sdcard")
		addIfDir("/", "/")
	}
	return shortcuts
}

func (s *Server) handleHostFSList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.isHostAuthorized(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Доступно только хосту сервера"})
		return
	}

	shortcuts := buildFSShortcuts()
	rawPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if rawPath == "__roots__" {
		writeJSON(w, http.StatusOK, map[string]any{
			"path":      "__roots__",
			"parent":    "",
			"shortcuts": shortcuts,
			"entries":   shortcuts,
		})
		return
	}

	if rawPath == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			rawPath = home
		} else {
			rawPath = "."
		}
	}
	cleanPath := filepath.Clean(rawPath)
	if abs, err := filepath.Abs(cleanPath); err == nil {
		cleanPath = abs
	}

	dirEntries, err := os.ReadDir(cleanPath)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	parent := filepath.Dir(cleanPath)
	if parent == cleanPath {
		parent = "__roots__"
	}

	entries := make([]fsEntry, 0, len(dirEntries))
	for _, de := range dirEntries {
		name := de.Name()
		full := filepath.Join(cleanPath, name)
		if de.IsDir() {
			entries = append(entries, fsEntry{Name: name, Path: full, IsDir: true})
			continue
		}
		ext := filepath.Ext(name)
		kind := ""
		if k, _, _, ok := media.ClassifyExtension(ext); ok {
			kind = string(k)
		} else if isPlaylistFileExt(ext) {
			kind = "playlist"
		} else {
			continue
		}
		var sz int64
		if info, ierr := de.Info(); ierr == nil {
			sz = info.Size()
		}
		entries = append(entries, fsEntry{
			Name:  name,
			Path:  full,
			IsDir: false,
			Kind:  kind,
			Size:  sz,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"path":      cleanPath,
		"parent":    parent,
		"shortcuts": shortcuts,
		"entries":   entries,
	})
}

func (s *Server) handleHostAddPath(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.isHostAuthorized(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Доступно только хосту сервера"})
		return
	}
	var payload struct {
		Path      string   `json:"path"`
		Paths     []string `json:"paths"`
		Recursive *bool    `json:"recursive"`
		PlayNow   bool     `json:"playNow"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	var targets []string
	if p := strings.TrimSpace(payload.Path); p != "" {
		targets = append(targets, p)
	}
	for _, p := range payload.Paths {
		if t := strings.TrimSpace(p); t != "" {
			targets = append(targets, t)
		}
	}
	if len(targets) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "укажите путь к файлу или папке"})
		return
	}
	rec := true
	if payload.Recursive != nil {
		rec = *payload.Recursive
	}
	tracks, err := media.LoadInputs(targets, media.ScanOptions{
		Recursive:  rec,
		UseFFprobe: media.HasFFprobe(),
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if len(tracks) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "по указанному пути нет поддерживаемых медиафайлов"})
		return
	}
	snap, added := s.cfg.Engine.AppendTracks(tracks, payload.PlayNow)
	writeJSON(w, http.StatusOK, map[string]any{
		"added": len(added),
		"state": snap,
	})
}

func (s *Server) handleHostRemoveTrack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.canControlPlayback(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Нет доступа к управлению эфиром"})
		return
	}
	var payload struct {
		TrackID int `json:"trackId"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	snap := s.cfg.Engine.RemoveTrack(payload.TrackID)
	writeJSON(w, http.StatusOK, snap)
}

// handleCover serves embedded cover art for a track, with an in-memory cache.
func (s *Server) handleCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/cover/"), "/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid track id", http.StatusBadRequest)
		return
	}
	track, ok := s.cfg.Engine.TrackByID(id)
	if !ok || track.Path == "" {
		http.NotFound(w, r)
		return
	}
	data, mime, ok := s.coverCache.getOrLoad(track.Path, func() ([]byte, string, bool) {
		return media.ExtractCover(track.Path)
	})
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
