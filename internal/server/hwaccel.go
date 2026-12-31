package server

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func candidateGPUVideoEncoders(goos string) []string {
	switch goos {
	case "windows":
		return []string{"h264_nvenc", "h264_qsv", "h264_amf"}
	case "darwin":
		return []string{"h264_videotoolbox"}
	case "linux":
		return []string{"h264_nvenc", "h264_qsv"}
	default:
		return nil
	}
}

// detectVideoEncoder probes FFmpeg once at startup for a working hardware H.264
// encoder on the current OS and falls back to software libx264.
func detectVideoEncoder() string {
	candidates := candidateGPUVideoEncoders(runtime.GOOS)
	if len(candidates) == 0 {
		return "libx264"
	}

	ctxList, cancelList := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelList()
	out, err := exec.CommandContext(ctxList, "ffmpeg", "-hide_banner", "-encoders").Output()
	if err != nil {
		return "libx264"
	}
	listed := string(out)

	for _, enc := range candidates {
		if !strings.Contains(listed, enc) {
			continue
		}
		if probeVideoEncoder(enc) {
			return enc
		}
	}
	return "libx264"
}

func probeVideoEncoder(enc string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	args := []string{
		"-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc=duration=0.1:size=160x120:rate=10",
		"-frames:v", "1",
		"-c:v", enc,
		"-f", "null", "-",
	}
	if enc == "h264_qsv" {
		args = []string{
			"-hide_banner", "-loglevel", "error",
			"-f", "lavfi", "-i", "testsrc=duration=0.1:size=160x120:rate=10",
			"-frames:v", "1",
			"-pix_fmt", "nv12",
			"-c:v", enc,
			"-f", "null", "-",
		}
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	return cmd.Run() == nil
}
