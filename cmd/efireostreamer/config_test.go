package main

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

func newTestFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Bool("system-audio", false, "")
	fs.Bool("use-ffmpeg", false, "")
	fs.String("audio-backend", "auto", "")
	fs.String("stream-format", "auto", "")
	fs.String("audio-device", "", "")
	fs.String("audio-format", "", "")
	fs.String("bitrate", "192k", "")
	fs.Bool("hls", false, "")
	fs.String("host", "0.0.0.0", "")
	fs.Int("port", 8080, "")
	fs.Int("https-port", 8443, "")
	fs.String("title", "", "")
	fs.Bool("shuffle", false, "")
	fs.String("repeat", "all", "")
	fs.Int("volume", 100, "")
	fs.String("quality", "original", "")
	fs.Bool("paused", false, "")
	fs.Bool("recursive", true, "")
	fs.Bool("transcode", false, "")
	fs.Float64("chunk-seconds", 5.0, "")
	fs.String("pin", "", "")
	fs.Bool("http", false, "")
	fs.Bool("webrtc", true, "")
	fs.Bool("tokenless-granted", false, "")
	fs.Bool("require-token-local", false, "")
	fs.Bool("no-tui", false, "")
	fs.Bool("no-ffmpeg-download", false, "")
	return fs
}

func TestLoadOrCreateConfigCreatesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "efireostreamer.json")
	fs := newTestFlagSet()

	loadOrCreateConfig(fs, path, false)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected default config to be created: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("created config is invalid JSON: %v", err)
	}
	if parsed["port"] != float64(8080) || parsed["http"] != false || parsed["quality"] != "original" {
		t.Fatalf("unexpected default config values: %+v", parsed)
	}
}

func TestLoadOrCreateConfigRespectsExplicitFlag(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "efireostreamer.json")
	if err := os.WriteFile(path, []byte(`{"port":9090,"volume":55,"shuffle":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	fs := newTestFlagSet()
	if err := fs.Parse([]string{"-port", "7777"}); err != nil {
		t.Fatal(err)
	}

	loadOrCreateConfig(fs, path, false)

	if fs.Lookup("port").Value.String() != "7777" {
		t.Fatalf("explicit flag should win, got port=%s", fs.Lookup("port").Value.String())
	}
	if fs.Lookup("volume").Value.String() != "55" {
		t.Fatalf("expected volume=55 from config, got %s", fs.Lookup("volume").Value.String())
	}
	if fs.Lookup("shuffle").Value.String() != "true" {
		t.Fatalf("expected shuffle=true from config, got %s", fs.Lookup("shuffle").Value.String())
	}
}

func TestLoadOrCreateConfigInvalidJSONFallsBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "efireostreamer.json")
	if err := os.WriteFile(path, []byte(`{not valid json`), 0o644); err != nil {
		t.Fatal(err)
	}
	fs := newTestFlagSet()
	loadOrCreateConfig(fs, path, false)

	if fs.Lookup("port").Value.String() != "8080" {
		t.Fatalf("expected default port 8080 after invalid config, got %s", fs.Lookup("port").Value.String())
	}
}
