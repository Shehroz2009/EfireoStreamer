package media

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsYouTubeURL(t *testing.T) {
	yes := []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ",
		"https://music.youtube.com/playlist?list=PL123",
		"https://m.youtube.com/watch?v=abc",
	}
	for _, u := range yes {
		if !IsYouTubeURL(u) {
			t.Fatalf("expected YouTube URL: %s", u)
		}
	}
	no := []string{
		"https://example.com/radio.mp3",
		"https://notyoutube.com/watch?v=123",
		"/local/file.mp4",
	}
	for _, u := range no {
		if IsYouTubeURL(u) {
			t.Fatalf("did not expect YouTube URL: %s", u)
		}
	}
}

func TestLoadRemoteInputIPTVAndHLSAndPLSAndRadio(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/iptv.m3u", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/x-mpegurl")
		_, _ = w.Write([]byte("#EXTM3U\n#EXTINF:-1,News TV\nhttp://example.org/news.m3u8\n#EXTINF:-1,Chill Radio\nhttp://example.org/radio.mp3\n"))
	})
	mux.HandleFunc("/live.m3u8", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		_, _ = w.Write([]byte("#EXTM3U\n#EXT-X-TARGETDURATION:6\n#EXTINF:6.0,\nseg0.ts\n"))
	})
	mux.HandleFunc("/radio.pls", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/x-scpls")
		_, _ = w.Write([]byte("[playlist]\nFile1=http://example.org/stream1.mp3\nTitle1=Synth FM\nNumberOfEntries=1\n"))
	})
	mux.HandleFunc("/radio", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("Icy-Name", "Jazz Live FM")
		w.WriteHeader(http.StatusOK)
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	// IPTV M3U
	iptv, err := LoadRemoteInput(ts.URL+"/iptv.m3u", "")
	if err != nil || len(iptv) != 2 {
		t.Fatalf("expected 2 IPTV tracks, got len=%d err=%v", len(iptv), err)
	}
	if iptv[0].Title != "News TV" || !iptv[0].IsLive || iptv[1].Kind != KindAudio {
		t.Fatalf("unexpected IPTV tracks: %+v", iptv)
	}

	// Live HLS stream
	hlsTracks, err := LoadRemoteInput(ts.URL+"/live.m3u8", "My TV")
	if err != nil || len(hlsTracks) != 1 || !hlsTracks[0].IsLive || hlsTracks[0].Title != "My TV" {
		t.Fatalf("unexpected HLS track: %+v err=%v", hlsTracks, err)
	}

	// PLS radio
	plsTracks, err := LoadRemoteInput(ts.URL+"/radio.pls", "")
	if err != nil || len(plsTracks) != 1 || plsTracks[0].Title != "Synth FM" || plsTracks[0].Kind != KindAudio {
		t.Fatalf("unexpected PLS tracks: %+v err=%v", plsTracks, err)
	}

	// Direct Icecast radio with Icy-Name
	radioTracks, err := LoadRemoteInput(ts.URL+"/radio", "")
	if err != nil || len(radioTracks) != 1 || radioTracks[0].Title != "Jazz Live FM" || !radioTracks[0].IsRemote() {
		t.Fatalf("unexpected radio track: %+v err=%v", radioTracks, err)
	}
}

func TestLoadRemoteInputFromHTMLAndSnippet(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/stream.mp3", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.WriteHeader(http.StatusOK)
	})
	var baseURL string
	mux.HandleFunc("/radio/page", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><head><title>Cool Radio</title></head><body><script>var s=\"" + baseURL + "/stream.mp3\";</script></body></html>"))
	})
	mux.HandleFunc("/empty", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body>No stream here</body></html>"))
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()
	baseURL = ts.URL

	snippet := `<div class="RP-SCRIPT"><a class="RP-LINK" href="` + ts.URL + `/radio/page">Cool Radio</a></div>`
	tracks, err := LoadRemoteInput(snippet, "")
	if err != nil || len(tracks) != 1 {
		t.Fatalf("expected 1 extracted track from HTML snippet, got len=%d err=%v", len(tracks), err)
	}
	if tracks[0].SourceURL != ts.URL+"/stream.mp3" || tracks[0].Title != "Cool Radio" {
		t.Fatalf("unexpected extracted track: %+v", tracks[0])
	}

	if _, err := LoadRemoteInput(ts.URL+"/empty", ""); err == nil {
		t.Fatalf("expected helpful error for HTML page with no stream URL")
	}
}

func TestYtUpdateCooldownPreventsRepeat(t *testing.T) {
	ytUpdateMu.Lock()
	prev := ytLastUpdateAttempt
	ytLastUpdateAttempt = time.Now()
	ytUpdateMu.Unlock()
	defer func() {
		ytUpdateMu.Lock()
		ytLastUpdateAttempt = prev
		ytUpdateMu.Unlock()
	}()

	if tryAutoUpdateYtDlp() {
		t.Fatalf("expected tryAutoUpdateYtDlp() to return false during cooldown")
	}
}
