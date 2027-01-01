package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"efireostreamer/internal/hls"
	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
	"efireostreamer/internal/server"
	"efireostreamer/internal/sysaudio"
	"efireostreamer/internal/term"
	"efireostreamer/internal/webrtcstream"
	"efireostreamer/web"
)

var version = "2.0.1"

type tlsNoiseFilterWriter struct {
	w io.Writer
}

func (f tlsNoiseFilterWriter) Write(p []byte) (int, error) {
	if strings.Contains(string(p), "TLS handshake error") {
		return len(p), nil
	}
	return f.w.Write(p)
}

func main() {
	var (
		systemAudio       bool
		listDevices       bool
		useFFmpeg         bool
		audioBackend      string
		streamFormat      string
		audioDevice       string
		audioFormat       string
		bitrate           string
		enableHLS         bool
		host              string
		port              int
		httpsPort         int
		title             string
		shuffle           bool
		repeat            string
		volume            int
		quality           string
		startPaused       bool
		recursive         bool
		forceTranscode    bool
		chunkSeconds      float64
		pin               string
		token             string
		tokenlessGranted  bool
		requireTokenLocal bool
		plainHTTP         bool
		enableWebRTC      bool
		noFFmpegDownload  bool
		configPath        string
		noTUI             bool
		showVersion       bool
	)

	sysaudio.PrependBinaryDirToPATH()

	flag.BoolVar(&systemAudio, "system-audio", false, "Стримить все звуки системы в реальном времени (штатный захват без FFmpeg по умолчанию)")
	flag.BoolVar(&systemAudio, "s", false, "Сокращение для --system-audio")
	flag.BoolVar(&listDevices, "list-devices", false, "Показать доступные аудио-устройства захвата и выйти")
	flag.BoolVar(&useFFmpeg, "use-ffmpeg", false, "Использовать запасной прямой захват системного звука через FFmpeg")
	flag.StringVar(&audioBackend, "audio-backend", "auto", "Способ захвата системного звука: auto, native, ffmpeg")
	flag.StringVar(&streamFormat, "stream-format", "auto", "Формат живого аудио-потока --system-audio: auto, wav, mp3")
	flag.StringVar(&audioDevice, "audio-device", "", "Явно указать устройство захвата для --system-audio")
	flag.StringVar(&audioFormat, "audio-format", "", "Явно указать формат захвата FFmpeg (pulse, alsa, avfoundation, dshow)")
	flag.StringVar(&bitrate, "bitrate", "192k", "Битрейт MP3-потока при --stream-format mp3 или FFmpeg-захвате")
	flag.BoolVar(&enableHLS, "hls", false, "Включить HLS-трансляцию (/hls/live.m3u8) в режиме локальных файлов (требуется FFmpeg)")
	flag.StringVar(&host, "host", "0.0.0.0", "IP-адрес для прослушивания")
	flag.IntVar(&port, "port", 8080, "HTTP-порт сервера")
	flag.IntVar(&port, "p", 8080, "Сокращение для --port")
	flag.IntVar(&httpsPort, "https-port", 8443, "HTTPS-порт с локальным Root CA для авто-перехода (0 — отключить)")
	flag.StringVar(&title, "title", "", "Название трансляции")
	flag.BoolVar(&shuffle, "shuffle", false, "Включить перемешивание плейлиста при запуске")
	flag.StringVar(&repeat, "repeat", "all", "Режим повтора: off, all, one")
	flag.IntVar(&volume, "volume", 100, "Начальная громкость эфира (0–100)")
	flag.StringVar(&quality, "quality", "original", "Качество по умолчанию: original, 720p, 480p, 360p, audio (требуется FFmpeg для снижения)")
	flag.BoolVar(&startPaused, "paused", false, "Запустить эфир на паузе")
	flag.BoolVar(&recursive, "recursive", true, "Рекурсивно сканировать вложенные папки")
	flag.BoolVar(&forceTranscode, "transcode", false, "Принудительно перекодировать все файлы через FFmpeg")
	flag.Float64Var(&chunkSeconds, "chunk-seconds", 5.0, "Длина чанка буферизации в секундах (по умолчанию 5с под битрейт файла)")
	flag.StringVar(&pin, "pin", "", "8-значный цифровой PIN доступа к пульту управления /control (по умолчанию генерируется случайно)")
	flag.StringVar(&token, "token", "", "Устаревший алиас для --pin")
	flag.BoolVar(&plainHTTP, "http", false, "Отключить HTTPS и работать по обычному HTTP (по умолчанию включён TLS)")
	flag.BoolVar(&enableWebRTC, "webrtc", true, "Включить WebRTC-режим с задержкой <1с (требуется FFmpeg)")
	flag.BoolVar(&noFFmpegDownload, "no-ffmpeg-download", false, "Не скачивать FFmpeg автоматически при отсутствии")
	flag.StringVar(&configPath, "config", "", "Путь к JSON-конфигу (по умолчанию efireostreamer.json рядом с бинарником)")
	flag.BoolVar(&tokenlessGranted, "tokenless-granted", false, "Сразу пускать допущенных зрителей в /control без ввода токена")
	flag.BoolVar(&requireTokenLocal, "require-token-local", false, "Требовать токен даже при входе с этого компьютера")
	flag.BoolVar(&noTUI, "no-tui", false, "Отключить интерактивные горячие клавиши в терминале")
	flag.BoolVar(&showVersion, "version", false, "Показать версию и выйти")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `EfireoStreamer v%s — кроссплатформенный сервер живой трансляции в локальной сети

Использование:
  efireostreamer [флаги] <файл | папка | плейлист.m3u/.pls/.json> [...]
  efireostreamer --system-audio [флаги]

Примеры:
  efireostreamer ./music
  efireostreamer movie.mp4 --hls
  efireostreamer playlist.m3u ./extra_tracks --shuffle
  efireostreamer --system-audio --port 8080
  efireostreamer --system-audio --use-ffmpeg
  efireostreamer --list-devices

Флаги:
`, version)
		flag.PrintDefaults()
	}

	flag.Parse()

	cfgFile := configPath
	explicitCfg := configPath != ""
	if cfgFile == "" {
		cfgFile = filepath.Join(sysaudio.BinaryDir(), "efireostreamer.json")
	}
	loadOrCreateConfig(flag.CommandLine, cfgFile, explicitCfg)

	if showVersion {
		fmt.Printf("efireostreamer v%s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return
	}

	if listDevices {
		printAudioDevices()
		return
	}

	if !noFFmpegDownload && !sysaudio.HasFFmpeg() {
		sysaudio.EnsureFFmpeg(sysaudio.BinaryDir())
	}

	inputs := flag.Args()
	if !systemAudio && len(inputs) == 0 {
		fmt.Println("Подсказка: медиа не указаны при запуске — добавьте файлы, ссылки или YouTube через /control.")
	}

	backendMode := sysaudio.BackendMode(strings.ToLower(strings.TrimSpace(audioBackend)))
	switch backendMode {
	case sysaudio.BackendAuto, sysaudio.BackendNative, sysaudio.BackendFFmpeg:
	default:
		fmt.Fprintf(os.Stderr, "Ошибка: неверное значение --audio-backend %q (допустимо: auto, native, ffmpeg)\n", audioBackend)
		os.Exit(1)
	}
	if useFFmpeg {
		backendMode = sysaudio.BackendFFmpeg
	}

	outFormat := sysaudio.StreamFormat(strings.ToLower(strings.TrimSpace(streamFormat)))
	switch outFormat {
	case sysaudio.FormatAuto, sysaudio.FormatWAV, sysaudio.FormatMP3:
	default:
		fmt.Fprintf(os.Stderr, "Ошибка: неверное значение --stream-format %q (допустимо: auto, wav, mp3)\n", streamFormat)
		os.Exit(1)
	}

	repeatMode := player.RepeatMode(strings.ToLower(strings.TrimSpace(repeat)))
	switch repeatMode {
	case player.RepeatOff, player.RepeatAll, player.RepeatOne:
	default:
		fmt.Fprintf(os.Stderr, "Ошибка: неверное значение --repeat %q (допустимо: off, all, one)\n", repeat)
		os.Exit(1)
	}

	qualityPreset, ok := player.ParseQuality(strings.ToLower(strings.TrimSpace(quality)))
	if !ok {
		fmt.Fprintf(os.Stderr, "Ошибка: неверное значение --quality %q (допустимо: original, 720p, 480p, 360p, audio)\n", quality)
		os.Exit(1)
	}
	if qualityPreset != player.QualityOriginal && !sysaudio.HasFFmpeg() {
		fmt.Fprintln(os.Stderr, "Предупреждение: ffmpeg не найден — снижение качества будет недоступно, используется original.")
		qualityPreset = player.QualityOriginal
	}

	// PIN имеет приоритет над устаревшим --token; иначе генерируем 8 значный цифровой PIN.
	if pin == "" {
		pin = token
	}
	if pin == "" {
		pin = server.GenerateNumericPIN(8)
		fmt.Printf("Сгенерирован PIN управления: %s (задайте свой через --pin или --config)\n", pin)
	}
	token = pin

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	var (
		engine      *player.Engine
		broadcaster *sysaudio.Broadcaster
		mediaHLS    *hls.MediaBroadcaster
	)

	if systemAudio {
		engine = player.NewEngine(player.Config{
			Mode:             player.ModeSystemAudio,
			StreamTitle:      title,
			AutoPlay:         !startPaused,
			Repeat:           repeatMode,
			Volume:           volume,
			Quality:          qualityPreset,
			TokenlessGranted: tokenlessGranted,
		})
		defer engine.Close()

		broadcaster = sysaudio.NewBroadcaster(sysaudio.Options{
			Backend:      backendMode,
			StreamFormat: outFormat,
			Device:       audioDevice,
			FFmpegFormat: audioFormat,
			Bitrate:      bitrate,
			OnHLSReady: func(ready bool) {
				engine.SetHLSReady(ready)
			},
		})
		broadcaster.SetPaused(startPaused)
		if err := broadcaster.Start(ctx); err != nil {
			broadcaster.Close()
			fmt.Fprintf(os.Stderr, "Ошибка запуска захвата системного звука: %v\n", err)
			os.Exit(1)
		}
		defer broadcaster.Close()

		engine.SetSystemAudioInfo(broadcaster.DisplayName(), string(broadcaster.StreamFormat()), broadcaster.StreamPath())
		if hint := broadcaster.SetupHint(); hint != "" {
			fmt.Println("Подсказка:", hint)
		}
	} else {
		var tracks []media.Track
		if len(inputs) > 0 {
			var err error
			tracks, err = media.LoadInputs(inputs, media.ScanOptions{
				Recursive:  recursive,
				UseFFprobe: media.HasFFprobe(),
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка загрузки медиа: %v\n", err)
				os.Exit(1)
			}
		}

		activeMediaHLS := enableHLS && sysaudio.HasFFmpeg()
		if enableHLS && !sysaudio.HasFFmpeg() {
			fmt.Fprintln(os.Stderr, "Предупреждение: ffmpeg не найден — флаг --hls отключён, используется прямая трансляция.")
		}

		engine = player.NewEngine(player.Config{
			Mode:             player.ModeMedia,
			StreamTitle:      title,
			Tracks:           tracks,
			Shuffle:          shuffle,
			Repeat:           repeatMode,
			AutoPlay:         !startPaused,
			TranscodeEnabled: forceTranscode,
			MediaHLSEnabled:  activeMediaHLS,
			TokenlessGranted: tokenlessGranted,
			Volume:           volume,
			Quality:          qualityPreset,
		})
		defer engine.Close()

		if activeMediaHLS {
			var err error
			mediaHLS, err = hls.NewMediaBroadcaster(engine)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Предупреждение: не удалось запустить HLS-поток: %v\n", err)
			} else {
				mediaHLS.Start(ctx)
				defer mediaHLS.Close()
			}
		}
	}

	listenAddr := fmt.Sprintf("%s:%d", host, port)
	httpLn, err := net.Listen("tcp", listenAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось открыть порт %s: %v\n", listenAddr, err)
		os.Exit(1)
	}
	actualPort := httpLn.Addr().(*net.TCPAddr).Port

	var (
		tlsLn           net.Listener
		actualHTTPSPort int
		caPEM           []byte
	)
	if !plainHTTP && httpsPort > 0 {
		cert, certCAPEM, _, terr := server.EnsureTLSWithCA(tlsCacheDir(), append(server.DiscoverLANIPs(), localHostname()))
		if terr != nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: не удалось создать Root CA/TLS-сертификат (%v), работает только HTTP\n", terr)
		} else {
			httpsAddr := fmt.Sprintf("%s:%d", host, httpsPort)
			rawTLS, lerr := net.Listen("tcp", httpsAddr)
			if lerr != nil {
				fmt.Fprintf(os.Stderr, "Предупреждение: не удалось открыть HTTPS-порт %s (%v), работает только HTTP\n", httpsAddr, lerr)
			} else {
				actualHTTPSPort = rawTLS.Addr().(*net.TCPAddr).Port
				tlsLn = tls.NewListener(rawTLS, &tls.Config{
					Certificates: []tls.Certificate{*cert},
					MinVersion:   tls.VersionTLS12,
				})
				caPEM = certCAPEM
			}
		}
	}

	var webrtcHub *webrtcstream.Hub
	if enableWebRTC && sysaudio.HasFFmpeg() {
		var werr error
		webrtcHub, werr = webrtcstream.NewHub(webrtcstream.Config{
			Engine:      engine,
			Broadcaster: broadcaster,
		})
		if werr != nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: не удалось запустить WebRTC-хаб: %v\n", werr)
		}
	}

	srv := server.New(server.Config{
		Engine:                engine,
		Broadcaster:           broadcaster,
		MediaHLS:              mediaHLS,
		WebRTC:                webrtcHub,
		StaticFS:              web.StaticFS(),
		HostToken:             token,
		AllowLocalhostControl: !requireTokenLocal,
		ForceTranscode:        forceTranscode,
		ChunkSeconds:          chunkSeconds,
		Port:                  actualPort,
		HTTPSPort:             actualHTTPSPort,
		CACertPEM:             caPEM,
		UseTLS:                actualHTTPSPort > 0,
	})

	httpServer := &http.Server{
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
	}
	var httpsServer *http.Server
	if tlsLn != nil {
		httpsServer = &http.Server{
			Handler:           srv,
			ReadHeaderTimeout: 10 * time.Second,
			ErrorLog:          log.New(tlsNoiseFilterWriter{w: os.Stderr}, "", log.LstdFlags),
		}
	}

	printStartupBanner(engine.Snapshot(), broadcaster, actualPort, actualHTTPSPort, token, requireTokenLocal, webrtcHub != nil)

	serverErrCh := make(chan error, 2)
	go func() {
		if err := httpServer.Serve(httpLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()
	if httpsServer != nil {
		go func() {
			if err := httpsServer.Serve(tlsLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
				fmt.Fprintf(os.Stderr, "Предупреждение HTTPS-сервера: %v\n", err)
			}
		}()
	}

	if !noTUI {
		tui := term.NewController(engine, broadcaster, cancel)
		go tui.Run(ctx)
	}

	select {
	case <-ctx.Done():
		fmt.Println("\nОстановка сервера...")
	case err := <-serverErrCh:
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка HTTP-сервера: %v\n", err)
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutdownCancel()
	_ = httpServer.Shutdown(shutdownCtx)
	if httpsServer != nil {
		_ = httpsServer.Shutdown(shutdownCtx)
	}
	srv.Close()
}

func printAudioDevices() {
	fmt.Printf("ОС: %s/%s | FFmpeg найден: %v\n\n", runtime.GOOS, runtime.GOARCH, sysaudio.HasFFmpeg())
	devices, err := sysaudio.ListDevices()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка получения списка устройств: %v\n", err)
		os.Exit(1)
	}
	if len(devices) == 0 {
		fmt.Println("Устройства захвата не найдены.")
		return
	}
	fmt.Println("Доступные аудио-устройства:")
	for _, d := range devices {
		tags := ""
		if d.Recommended {
			tags = " [РЕКОМЕНДУЕТСЯ / LOOPBACK]"
		} else if d.IsLoopback {
			tags = " [LOOPBACK]"
		}
		fmt.Printf("  - ID: %-36s  Имя: %s%s\n", d.ID, d.Name, tags)
	}
}

func printStartupBanner(snap player.Snapshot, b *sysaudio.Broadcaster, port int, httpsPort int, token string, requireTokenLocal bool, webrtcOn bool) {
	lanURLs := server.FormatLANURLsScheme("http", port)
	fmt.Println("══════════════════════════════════════════════════════════════")
	fmt.Printf("  EfireoStreamer v%s (%s/%s) — Прямой эфир запущен\n", version, runtime.GOOS, runtime.GOARCH)
	fmt.Println("══════════════════════════════════════════════════════════════")
	if snap.Mode == player.ModeSystemAudio {
		backend := ""
		streamPath := "/stream/live.mp3"
		hasHLS := false
		if b != nil {
			backend = b.BackendName()
			streamPath = b.StreamPath()
			hasHLS = b.HLSDir() != ""
		}
		fmt.Printf("  Режим:         Системный звук [%s] (%s)\n", backend, snap.SystemAudioDevice)
		fmt.Printf("  Прямой поток:  %s  (также /audio)\n", streamPath)
		if hasHLS {
			fmt.Printf("  HLS-поток:     /stream/hls/live.m3u8  (также /hls/live.m3u8)\n")
		}
	} else {
		fmt.Printf("  Режим:         Медиа-плейлист (%d треков) | shuffle=%v repeat=%s\n",
			len(snap.Queue), snap.Shuffle, snap.Repeat)
		if snap.MediaHLSEnabled {
			fmt.Printf("  HLS-поток:     http://localhost:%d/hls/live.m3u8  (VLC / mpv / Safari)\n", port)
		}
	}
	fmt.Println()
	fmt.Println("  Для зрителей в сети (HTTP — без предупреждений браузера):")
	fmt.Printf("    • http://localhost:%d  (с этого устройства автопереход в /control)\n", port)
	for _, u := range lanURLs {
		fmt.Printf("    • %s\n", u)
	}
	if httpsPort > 0 {
		httpsURLs := server.FormatLANURLsScheme("https", httpsPort)
		fmt.Println("  HTTPS (автопереход для устройств с установленным Root CA):")
		for _, u := range httpsURLs {
			fmt.Printf("    • %s\n", u)
		}
		if len(lanURLs) > 0 {
			fmt.Printf("    • Root CA: %s/ca.crt\n", lanURLs[0])
		}
	}
	fmt.Println()
	fmt.Println("  Пульт управления хоста:")
	if requireTokenLocal {
		fmt.Printf("    • http://localhost:%d/control?token=%s\n", port, token)
	} else {
		fmt.Printf("    • http://localhost:%d/control\n", port)
	}
	if len(lanURLs) > 0 {
		fmt.Printf("    • %s/control?token=%s  (управление с телефона в LAN)\n", lanURLs[0], token)
	}
	tokenlessLabel := "ВЫКЛ"
	if snap.TokenlessGranted {
		tokenlessLabel = "ВКЛ"
	}
	fmt.Printf("  PIN хоста:      %s | Без PIN для допущенных: %s\n", token, tokenlessLabel)
	if webrtcOn {
		fmt.Printf("  WebRTC:         включён (/api/webrtc/offer, задержка <1с)\n")
	}
	fmt.Println("══════════════════════════════════════════════════════════════")
}

// tlsCacheDir returns a per-user directory for the self-signed TLS certificate cache.
func tlsCacheDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "EfireoStreamer")
	_ = os.MkdirAll(dir, 0o700)
	return dir
}

func localHostname() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return h
}

var defaultConfigKeys = []string{
	"system-audio",
	"use-ffmpeg",
	"audio-backend",
	"stream-format",
	"audio-device",
	"audio-format",
	"bitrate",
	"hls",
	"host",
	"port",
	"https-port",
	"title",
	"shuffle",
	"repeat",
	"volume",
	"quality",
	"paused",
	"recursive",
	"transcode",
	"chunk-seconds",
	"pin",
	"http",
	"webrtc",
	"tokenless-granted",
	"require-token-local",
	"no-tui",
	"no-ffmpeg-download",
}

func buildDefaultConfig(fs *flag.FlagSet) map[string]any {
	cfg := make(map[string]any, len(defaultConfigKeys))
	for _, name := range defaultConfigKeys {
		f := fs.Lookup(name)
		if f == nil {
			continue
		}
		def := f.DefValue
		if def == "true" {
			cfg[name] = true
		} else if def == "false" {
			cfg[name] = false
		} else if iv, err := strconv.Atoi(def); err == nil && (name == "port" || name == "https-port" || name == "volume") {
			cfg[name] = iv
		} else if fv, err := strconv.ParseFloat(def, 64); err == nil && name == "chunk-seconds" {
			cfg[name] = fv
		} else {
			cfg[name] = def
		}
	}
	return cfg
}

// loadOrCreateConfig automatically writes a full default JSON config when absent,
// or loads it when present while letting explicit CLI flags win.
// Invalid JSON logs a warning and falls back to defaults instead of aborting startup.
func loadOrCreateConfig(fs *flag.FlagSet, path string, explicitPath bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := buildDefaultConfig(fs)
			out, merr := json.MarshalIndent(cfg, "", "  ")
			if merr != nil {
				fmt.Fprintf(os.Stderr, "Предупреждение: не удалось сформировать конфиг по умолчанию: %v\n", merr)
				return
			}
			out = append(out, '\n')
			if dir := filepath.Dir(path); dir != "" && dir != "." {
				_ = os.MkdirAll(dir, 0o755)
			}
			if werr := os.WriteFile(path, out, 0o644); werr != nil {
				fmt.Fprintf(os.Stderr, "Предупреждение: не удалось сохранить конфиг по умолчанию %s: %v\n", path, werr)
				return
			}
			fmt.Printf("Создан конфиг по умолчанию: %s\n", path)
			return
		}
		fmt.Fprintf(os.Stderr, "Предупреждение: не удалось прочитать конфиг %s (%v) — используются значения по умолчанию\n", path, err)
		return
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		fmt.Fprintf(os.Stderr, "Предупреждение: конфиг %s повреждён (%v) — используются значения по умолчанию\n", path, err)
		return
	}
	if raw == nil {
		fmt.Fprintf(os.Stderr, "Предупреждение: конфиг %s пуст или не является объектом JSON — используются значения по умолчанию\n", path)
		return
	}

	explicit := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })

	applied := 0
	for name, val := range raw {
		if explicit[name] {
			continue
		}
		f := fs.Lookup(name)
		if f == nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: ключ конфига %q не соответствует ни одному флагу — пропущен\n", name)
			continue
		}
		var s string
		switch v := val.(type) {
		case string:
			s = v
		case bool:
			s = strconv.FormatBool(v)
		case float64:
			s = strconv.FormatFloat(v, 'f', -1, 64)
		default:
			fmt.Fprintf(os.Stderr, "Предупреждение: ключ конфига %q имеет неподдерживаемый тип — пропущен\n", name)
			continue
		}
		if err := f.Value.Set(s); err != nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: значение конфига %q=%v не принято: %v\n", name, val, err)
			continue
		}
		applied++
	}
	if applied > 0 || explicitPath {
		fmt.Printf("Загружен конфиг %s: применено значений: %d\n", path, applied)
	}
}
