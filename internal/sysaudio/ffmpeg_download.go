package sysaudio

import (
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// BinaryDir returns the directory containing the running efireostreamer executable.
func BinaryDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

// PrependBinaryDirToPATH ensures binaries placed next to efireostreamer (ffmpeg/ffprobe)
// are discovered first by exec.LookPath and exec.Command.
func PrependBinaryDirToPATH() {
	dir := BinaryDir()
	if dir == "" {
		return
	}
	cur := os.Getenv("PATH")
	sep := string(os.PathListSeparator)
	for _, entry := range strings.Split(cur, sep) {
		if strings.EqualFold(filepath.Clean(entry), filepath.Clean(dir)) {
			return
		}
	}
	if cur == "" {
		_ = os.Setenv("PATH", dir)
	} else {
		_ = os.Setenv("PATH", dir+sep+cur)
	}
}

func ffmpegStaticAsset(goos, goarch string) string {
	switch goos {
	case "windows":
		if goarch == "amd64" {
			return "ffmpeg-win32-x64.gz"
		}
	case "linux":
		switch goarch {
		case "amd64":
			return "ffmpeg-linux-x64.gz"
		case "arm64":
			return "ffmpeg-linux-arm64.gz"
		}
	case "darwin":
		switch goarch {
		case "amd64":
			return "ffmpeg-darwin-x64.gz"
		case "arm64":
			return "ffmpeg-darwin-arm64.gz"
		}
	}
	return ""
}

// EnsureFFmpeg checks whether ffmpeg is available (including in binDir) and,
// if missing on supported desktop platforms, downloads a static binary into binDir.
func EnsureFFmpeg(binDir string) bool {
	if binDir == "" {
		binDir = BinaryDir()
	}
	PrependBinaryDirToPATH()
	if HasFFmpeg() {
		return true
	}

	if runtime.GOOS == "android" {
		fmt.Fprintln(os.Stderr, "FFmpeg не найден. В Termux установите его командой: pkg install ffmpeg")
		return false
	}
	if runtime.GOOS == "ios" {
		fmt.Fprintln(os.Stderr, "FFmpeg не найден. В iSH установите его командой: apk add ffmpeg")
		return false
	}

	asset := ffmpegStaticAsset(runtime.GOOS, runtime.GOARCH)
	if asset == "" {
		fmt.Fprintf(os.Stderr, "Предупреждение: авто-загрузка FFmpeg для %s/%s не поддерживается — установите ffmpeg вручную.\n", runtime.GOOS, runtime.GOARCH)
		return false
	}

	exeName := "ffmpeg"
	if runtime.GOOS == "windows" {
		exeName = "ffmpeg.exe"
	}
	destPath := filepath.Join(binDir, exeName)
	primaryURL := "https://github.com/eugeneware/ffmpeg-static/releases/latest/download/" + asset

	fmt.Printf("FFmpeg не найден — скачиваю в %s ...\n", binDir)
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Предупреждение: не удалось подготовить папку %s: %v\n", binDir, err)
		return false
	}

	client := &http.Client{Timeout: 60 * time.Second}
	if err := downloadGzippedBinary(client, primaryURL, destPath); err == nil {
		fmt.Printf("FFmpeg успешно установлен: %s\n", destPath)
		PrependBinaryDirToPATH()
		return HasFFmpeg()
	} else {
		fmt.Fprintf(os.Stderr, "Предупреждение: не удалось скачать FFmpeg с основного источника: %v\n", err)
	}

	// Windows fallback: official gyan.dev essentials archive (contains ffmpeg.exe + ffprobe.exe).
	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
		fallbackURL := "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip"
		fmt.Println("Пробую резервный источник (gyan.dev)...")
		if err := downloadGyanZip(client, fallbackURL, binDir); err == nil {
			fmt.Printf("FFmpeg успешно установлен в %s\n", binDir)
			PrependBinaryDirToPATH()
			return HasFFmpeg()
		} else {
			fmt.Fprintf(os.Stderr, "Предупреждение: резервная загрузка FFmpeg не удалась: %v\n", err)
		}
	}

	return false
}

func downloadGzippedBinary(client *http.Client, url, destPath string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "EfireoStreamer-FFmpeg-Bootstrap")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return fmt.Errorf("gzip: %w", err)
	}
	defer gz.Close()

	tmpPath := destPath + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, gz)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return closeErr
	}

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func downloadGyanZip(client *http.Client, url, binDir string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "EfireoStreamer-FFmpeg-Bootstrap")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmpZip := filepath.Join(binDir, "ffmpeg-download.zip.tmp")
	zf, err := os.Create(tmpZip)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(zf, resp.Body)
	closeErr := zf.Close()
	defer os.Remove(tmpZip)
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}

	zr, err := zip.OpenReader(tmpZip)
	if err != nil {
		return err
	}
	defer zr.Close()

	foundFFmpeg := false
	for _, entry := range zr.File {
		base := strings.ToLower(filepath.Base(entry.Name))
		if base != "ffmpeg.exe" && base != "ffprobe.exe" {
			continue
		}
		if err := extractZipFile(entry, filepath.Join(binDir, base)); err != nil {
			return err
		}
		if base == "ffmpeg.exe" {
			foundFFmpeg = true
		}
	}
	if !foundFFmpeg {
		return fmt.Errorf("ffmpeg.exe not found in archive")
	}
	return nil
}

func extractZipFile(entry *zip.File, destPath string) error {
	rc, err := entry.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	tmpPath := destPath + ".tmp"
	out, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, rc)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return closeErr
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}
