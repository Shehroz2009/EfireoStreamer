package server

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"efireostreamer/internal/media"
)

const maxSubtitleCacheEntries = 32

var reSRTTimestamp = regexp.MustCompile(`(\d{2}:\d{2}:\d{2}),(\d{3})(\s*-->\s*\d{2}:\d{2}:\d{2}),(\d{3})`)

// convertSRTToVTT converts SubRip (.srt) text to WebVTT (.vtt).
func convertSRTToVTT(srt string) string {
	s := strings.TrimPrefix(srt, "\uFEFF")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = reSRTTimestamp.ReplaceAllString(s, "$1.$2$3.$4")
	s = strings.TrimSpace(s)
	if s == "" {
		return "WEBVTT\n"
	}
	return "WEBVTT\n\n" + s + "\n"
}

func findSidecarSubtitle(videoPath string) ([]byte, bool) {
	if videoPath == "" {
		return nil, false
	}
	ext := filepath.Ext(videoPath)
	base := strings.TrimSuffix(videoPath, ext)

	if data, err := os.ReadFile(base + ".vtt"); err == nil && len(data) > 0 {
		return data, true
	}
	if data, err := os.ReadFile(base + ".srt"); err == nil && len(data) > 0 {
		return []byte(convertSRTToVTT(string(data))), true
	}
	return nil, false
}

type subtitleCacheStore struct {
	mu      sync.Mutex
	maxSize int
	entries map[int][]byte // nil value means negative-cached (no subtitles)
	order   []int
}

func newSubtitleCacheStore(maxSize int) *subtitleCacheStore {
	return &subtitleCacheStore{
		maxSize: maxSize,
		entries: make(map[int][]byte),
	}
}

func (c *subtitleCacheStore) get(trackID int) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.entries[trackID]
	return v, ok
}

func (c *subtitleCacheStore) set(trackID int, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[trackID]; !exists {
		if len(c.order) >= c.maxSize && c.maxSize > 0 {
			evict := c.order[0]
			c.order = c.order[1:]
			delete(c.entries, evict)
		}
		c.order = append(c.order, trackID)
	}
	c.entries[trackID] = data
}

func extractEmbeddedSubtitles(videoPath string) ([]byte, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-hide_banner", "-loglevel", "error",
		"-i", videoPath,
		"-map", "0:s:0",
		"-f", "webvtt", "pipe:1",
	)
	out, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(out))) < 6 {
		return nil, false
	}
	return out, true
}

func (s *Server) handleSubtitles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/subtitles/")
	idStr = strings.Trim(idStr, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	track, ok := s.cfg.Engine.TrackByID(id)
	if !ok || track.IsRemote() || track.Kind != media.KindVideo {
		http.NotFound(w, r)
		return
	}

	var vtt []byte
	if cached, found := s.subtitleCache.get(id); found {
		vtt = cached
	} else {
		if data, ok := findSidecarSubtitle(track.Path); ok {
			vtt = data
		} else if s.hasFFmpeg {
			if data, ok := extractEmbeddedSubtitles(track.Path); ok {
				vtt = data
			}
		}
		s.subtitleCache.set(id, vtt)
	}

	if len(vtt) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=300")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(vtt)
}
