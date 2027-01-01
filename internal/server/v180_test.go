package server

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
	"efireostreamer/web"
)

func TestConvertSRTToVTT(t *testing.T) {
	srt := "\uFEFF1\r\n00:00:01,250 --> 00:00:04,500\r\nПривет, мир!\r\n"
	vtt := convertSRTToVTT(srt)
	if !strings.HasPrefix(vtt, "WEBVTT\n\n") {
		t.Fatalf("expected WEBVTT header, got %q", vtt)
	}
	if !strings.Contains(vtt, "00:00:01.250 --> 00:00:04.500") {
		t.Fatalf("expected converted timestamp dots, got %q", vtt)
	}
	if !strings.Contains(vtt, "Привет, мир!") {
		t.Fatalf("expected subtitle text preserved, got %q", vtt)
	}
}

func TestSubtitlesEndpointSidecar(t *testing.T) {
	dir := t.TempDir()
	videoPath := filepath.Join(dir, "movie.mp4")
	srtPath := filepath.Join(dir, "movie.srt")
	if err := os.WriteFile(videoPath, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(srtPath, []byte("1\n00:00:00,500 --> 00:00:02,000\nТест субтитров\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	eng := player.NewEngine(player.Config{
		Mode: player.ModeMedia,
		Tracks: []media.Track{
			{ID: 0, Title: "Movie", Path: videoPath, Kind: media.KindVideo, Duration: 60},
		},
	})
	defer eng.Close()
	srv := New(Config{Engine: eng, StaticFS: web.StaticFS()})
	defer srv.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/subtitles/0", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/vtt") {
		t.Fatalf("expected text/vtt content type, got %q", rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Body.String(), "WEBVTT") || !strings.Contains(rec.Body.String(), "Тест субтитров") {
		t.Fatalf("unexpected vtt body: %q", rec.Body.String())
	}
}

func TestExportPlaylistM3U(t *testing.T) {
	eng := player.NewEngine(player.Config{
		Mode: player.ModeMedia,
		Tracks: []media.Track{
			{ID: 0, Title: "Local Song", Artist: "DJ", Path: "/music/song.mp3", Kind: media.KindAudio, Duration: 185.4},
			{ID: 1, Title: "Online Radio", SourceURL: "https://radio.example/stream.mp3", Kind: media.KindAudio, IsLive: true},
		},
	})
	defer eng.Close()
	srv := New(Config{Engine: eng, StaticFS: web.StaticFS()})
	defer srv.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/playlist.m3u", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"#EXTM3U",
		"#EXTINF:185,DJ - Local Song",
		"/music/song.mp3",
		"#EXTINF:-1,Online Radio",
		"https://radio.example/stream.mp3",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected playlist to contain %q, got:\n%s", want, body)
		}
	}
}

func TestBuildTranscodeArgsGPUEncoders(t *testing.T) {
	track := media.Track{Path: "/tmp/movie.mkv", Kind: media.KindVideo}
	cases := []struct {
		enc  string
		want []string
	}{
		{"h264_nvenc", []string{"-c:v h264_nvenc", "-rc vbr", "-cq 22", "flags=lanczos"}},
		{"h264_qsv", []string{"-c:v h264_qsv", "-global_quality 22", "-pix_fmt nv12"}},
		{"h264_amf", []string{"-c:v h264_amf", "-rc cqp", "-qp_i 22"}},
		{"h264_videotoolbox", []string{"-c:v h264_videotoolbox", "-q:v 65"}},
	}
	for _, tc := range cases {
		args, ct := buildTranscodeArgsForEncoder(track, 0, player.Quality720p, tc.enc)
		if ct != "video/mp4" {
			t.Fatalf("%s: expected video/mp4, got %s", tc.enc, ct)
		}
		joined := strings.Join(args, " ")
		for _, w := range tc.want {
			if !strings.Contains(joined, w) {
				t.Fatalf("%s: expected %q in %s", tc.enc, w, joined)
			}
		}
	}
}

func TestEncodePCMFrame(t *testing.T) {
	pcm := []byte{1, 2, 3, 4}
	frame := encodePCMFrame(1767200000123, 48000, pcm)
	if len(frame) != pcmHeaderBytes+len(pcm) {
		t.Fatalf("expected len %d, got %d", pcmHeaderBytes+len(pcm), len(frame))
	}
	gotTS := binary.LittleEndian.Uint64(frame[0:8])
	gotSR := binary.LittleEndian.Uint32(frame[8:12])
	if gotTS != 1767200000123 || gotSR != 48000 {
		t.Fatalf("unexpected header: ts=%d sr=%d", gotTS, gotSR)
	}
	if string(frame[12:]) != string(pcm) {
		t.Fatalf("unexpected payload: %v", frame[12:])
	}
}

func TestPCMSyncSupportsMediaAudioTrack(t *testing.T) {
	eng := player.NewEngine(player.Config{
		Mode: player.ModeMedia,
		Tracks: []media.Track{
			{ID: 0, Title: "Local Video", Path: "/tmp/movie.mp4", Kind: media.KindVideo, Duration: 120},
		},
		AutoPlay: true,
	})
	defer eng.Close()
	srv := New(Config{Engine: eng, StaticFS: web.StaticFS()})
	defer srv.Close()
	srv.hasFFmpeg = true

	spec, ok := srv.pcmHub.currentSource()
	if !ok {
		t.Fatalf("expected pcmSyncHub to support non-live media track")
	}
	if spec.kind != "media" || !spec.playing || spec.trackID != 0 {
		t.Fatalf("unexpected pcm source spec: %+v", spec)
	}
}
