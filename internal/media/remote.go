package media

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxRemotePlaylistBytes = 4 * 1024 * 1024 // 4 MiB
	maxHTMLProbeBytes      = 512 * 1024      // 512 KiB
	ytCacheTTL             = 15 * time.Minute
	ytUpdateCooldown       = 12 * time.Hour
	// BrowserUserAgent is used when fetching remote radio/stream URLs because
	// many stations reject default Go/Lavf user agents.
	BrowserUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
)

var (
	reSnippetHref   = regexp.MustCompile(`(?i)href\s*=\s*["'](https?://[^"']+)["']`)
	reSnippetSrc    = regexp.MustCompile(`(?i)src\s*=\s*["'](https?://[^"']+)["']`)
	reHTMLTitle     = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reStreamURL     = regexp.MustCompile(`https?://[^\s"'<>\\]+(?:\.(?:mp3|aac|ogg|opus|m3u8|pls|m3u)|/stream|/live|/radio)[^\s"'<>\\]*`)
	reRadiopotokID  = regexp.MustCompile(`(?i)radiopotok\.ru/radio/(\d+)`)
)

func extractURLFromSnippet(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, "<") {
		return s
	}
	if m := reSnippetHref.FindStringSubmatch(s); len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	if m := reSnippetSrc.FindStringSubmatch(s); len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	return s
}

func extractTitleFromHTML(body string) string {
	m := reHTMLTitle.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	t := strings.Join(strings.Fields(m[1]), " ")
	return strings.TrimSpace(t)
}

func extractStreamCandidate(body string) string {
	normalized := strings.ReplaceAll(body, `\/`, `/`)
	matches := reStreamURL.FindAllString(normalized, -1)
	for _, cand := range matches {
		lower := strings.ToLower(cand)
		if strings.HasSuffix(lower, ".js") || strings.HasSuffix(lower, ".css") || strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".svg") || strings.HasSuffix(lower, ".ico") {
			continue
		}
		if strings.Contains(lower, "radiopotok.ru/radio/") || strings.Contains(lower, "radiopotok.ru/f/script") {
			continue
		}
		return strings.TrimRight(cand, `",;)]}`)
	}
	return ""
}

// IsRemoteURL reports whether s starts with http:// or https://.
func IsRemoteURL(s string) bool {
	l := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://")
}

// IsYouTubeURL reports whether raw points to a YouTube video, short, or playlist.
func IsYouTubeURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com", "youtu.be", "www.youtu.be":
		return true
	}
	return false
}

// LoadRemoteInput resolves an online radio, IPTV playlist (.m3u/.m3u8/.pls),
// HTML embed snippet / radio page, live HLS stream, direct HTTP media URL,
// or YouTube video/playlist into Tracks.
func LoadRemoteInput(rawURL, customTitle string) ([]Track, error) {
	rawURL = extractURLFromSnippet(rawURL)
	if !IsRemoteURL(rawURL) {
		return nil, fmt.Errorf("некорректная ссылка: %s", rawURL)
	}
	if IsYouTubeURL(rawURL) {
		return loadYouTubeURL(rawURL, customTitle)
	}
	return loadHTTPURL(rawURL, customTitle, 0)
}

func loadHTTPURL(rawURL, customTitle string, depth int) ([]Track, error) {
	if depth > 2 {
		return nil, errors.New("слишком много перенаправлений при поиске аудиопотока")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", BrowserUserAgent)
	req.Header.Set("Icy-MetaData", "0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("сервер вернул HTTP %d для %s", resp.StatusCode, rawURL)
	}

	ctype := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
	if semi := strings.IndexByte(ctype, ';'); semi >= 0 {
		ctype = strings.TrimSpace(ctype[:semi])
	}

	u, _ := url.Parse(rawURL)
	urlPath := ""
	if u != nil {
		urlPath = strings.ToLower(u.Path)
	}

	isPlaylist := strings.HasSuffix(urlPath, ".m3u") ||
		strings.HasSuffix(urlPath, ".m3u8") ||
		strings.HasSuffix(urlPath, ".pls") ||
		strings.Contains(ctype, "mpegurl") ||
		strings.Contains(ctype, "scpls")

	if isPlaylist {
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxRemotePlaylistBytes))
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения плейлиста %s: %w", rawURL, err)
		}
		text := string(body)

		// Live or VOD HLS media/master playlist -> single playable stream.
		if strings.Contains(text, "#EXT-X-TARGETDURATION") || strings.Contains(text, "#EXT-X-STREAM-INF") {
			title := strings.TrimSpace(customTitle)
			if title == "" {
				title = guessTitleFromURL(rawURL)
			}
			return []Track{{
				SourceURL:      rawURL,
				IsLive:         !strings.Contains(text, "#EXT-X-ENDLIST"),
				FileName:       guessFileNameFromURL(rawURL),
				Title:          title,
				Artist:         "HLS / Онлайн-поток",
				Kind:           KindVideo,
				MimeType:       "video/mp4",
				NeedsTranscode: true,
			}}, nil
		}

		// Parse IPTV M3U or PLS playlist.
		var tracks []Track
		if strings.HasSuffix(urlPath, ".pls") || strings.Contains(ctype, "scpls") || strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), "[playlist]") {
			tracks = parseRemotePLS(rawURL, text)
		} else {
			tracks = parseRemoteM3U(rawURL, text)
		}
		if len(tracks) == 0 {
			return nil, errors.New("в удалённом плейлисте не найдено ни одной ссылки")
		}
		if customTitle != "" && len(tracks) == 1 {
			tracks[0].Title = strings.TrimSpace(customTitle)
		}
		return tracks, nil
	}

	// HTML radio page or JS widget snippet: try extracting a direct audio/video stream URL.
	if strings.HasPrefix(ctype, "text/html") || strings.HasPrefix(ctype, "application/javascript") || strings.HasPrefix(ctype, "text/javascript") {
		bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxHTMLProbeBytes))
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения страницы %s: %w", rawURL, err)
		}
		body := string(bodyBytes)
		pageTitle := strings.TrimSpace(customTitle)
		if pageTitle == "" && strings.HasPrefix(ctype, "text/html") {
			pageTitle = extractTitleFromHTML(body)
		}
		cand := extractStreamCandidate(body)
		if cand == "" {
			if m := reRadiopotokID.FindStringSubmatch(rawURL); len(m) >= 2 {
				scriptURL := "https://radiopotok.ru/f/script6.1/" + m[1] + ".js"
				if sreq, sErr := http.NewRequest(http.MethodGet, scriptURL, nil); sErr == nil {
					sreq.Header.Set("User-Agent", BrowserUserAgent)
					if sresp, sErr := client.Do(sreq); sErr == nil {
						sbody, _ := io.ReadAll(io.LimitReader(sresp.Body, maxHTMLProbeBytes))
						_ = sresp.Body.Close()
						cand = extractStreamCandidate(string(sbody))
					}
				}
			}
		}
		if cand != "" && cand != rawURL {
			return loadHTTPURL(cand, pageTitle, depth+1)
		}
		return nil, errors.New("Это HTML-страница, а не прямая ссылка на аудиопоток. Найдите прямую ссылку (.mp3 / .aac / .m3u8 / .pls) через F12 → Сеть (Network → Media) или на radio-browser.info")
	}

	// Direct HTTP audio/video stream or file.
	kind := KindAudio
	mime := ctype
	if strings.HasPrefix(ctype, "video/") {
		kind = KindVideo
	} else if strings.HasPrefix(ctype, "audio/") {
		kind = KindAudio
	} else if extKind, extMime, _, ok := ClassifyExtension(filepath.Ext(urlPath)); ok {
		kind = extKind
		if mime == "" || mime == "application/octet-stream" {
			mime = extMime
		}
	}
	if mime == "" || mime == "application/octet-stream" {
		if kind == KindVideo {
			mime = "video/mp4"
		} else {
			mime = "audio/mpeg"
		}
	}

	title := strings.TrimSpace(customTitle)
	artist := "Онлайн-поток"
	if icyName := strings.TrimSpace(resp.Header.Get("Icy-Name")); icyName != "" {
		if title == "" {
			title = icyName
		}
		artist = "Онлайн-радио"
	}
	if title == "" {
		title = guessTitleFromURL(rawURL)
	}

	isLive := resp.ContentLength <= 0
	return []Track{{
		SourceURL:      rawURL,
		IsLive:         isLive,
		FileName:       guessFileNameFromURL(rawURL),
		Title:          title,
		Artist:         artist,
		Kind:           kind,
		MimeType:       mime,
		Size:           resp.ContentLength,
		NeedsTranscode: true,
	}}, nil
}

func parseRemoteM3U(baseURL, content string) []Track {
	var tracks []Track
	pendingTitle := ""
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#EXTINF:") {
			if comma := strings.IndexByte(line, ','); comma >= 0 && comma+1 < len(line) {
				pendingTitle = strings.TrimSpace(line[comma+1:])
			}
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		resolved := resolveRelativeURL(baseURL, line)
		if !IsRemoteURL(resolved) {
			pendingTitle = ""
			continue
		}
		title := pendingTitle
		if title == "" {
			title = guessTitleFromURL(resolved)
		}
		kind := KindVideo
		mime := "video/mp4"
		lower := strings.ToLower(resolved)
		if strings.Contains(lower, "radio") || strings.HasSuffix(lower, ".mp3") || strings.HasSuffix(lower, ".aac") || strings.HasSuffix(lower, ".ogg") || strings.HasSuffix(lower, ".opus") {
			kind = KindAudio
			mime = "audio/mpeg"
		}
		tracks = append(tracks, Track{
			SourceURL:      resolved,
			IsLive:         true,
			FileName:       guessFileNameFromURL(resolved),
			Title:          title,
			Artist:         "IPTV / Онлайн-поток",
			Kind:           kind,
			MimeType:       mime,
			NeedsTranscode: true,
		})
		pendingTitle = ""
	}
	return tracks
}

func parseRemotePLS(baseURL, content string) []Track {
	files := make(map[int]string)
	titles := make(map[int]string)
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(line[:eq]))
		v := strings.TrimSpace(line[eq+1:])
		if strings.HasPrefix(k, "file") {
			if n, err := strconv.Atoi(k[4:]); err == nil {
				files[n] = v
			}
		} else if strings.HasPrefix(k, "title") {
			if n, err := strconv.Atoi(k[5:]); err == nil {
				titles[n] = v
			}
		}
	}
	keys := make([]int, 0, len(files))
	for n := range files {
		keys = append(keys, n)
	}
	sort.Ints(keys)

	var tracks []Track
	for _, n := range keys {
		resolved := resolveRelativeURL(baseURL, files[n])
		if !IsRemoteURL(resolved) {
			continue
		}
		title := titles[n]
		if title == "" {
			title = guessTitleFromURL(resolved)
		}
		tracks = append(tracks, Track{
			SourceURL:      resolved,
			IsLive:         true,
			FileName:       guessFileNameFromURL(resolved),
			Title:          title,
			Artist:         "Онлайн-радио (PLS)",
			Kind:           KindAudio,
			MimeType:       "audio/mpeg",
			NeedsTranscode: true,
		})
	}
	return tracks
}

func resolveRelativeURL(baseRaw, target string) string {
	target = strings.TrimSpace(target)
	if IsRemoteURL(target) {
		return target
	}
	base, err := url.Parse(baseRaw)
	if err != nil {
		return target
	}
	ref, err := url.Parse(target)
	if err != nil {
		return target
	}
	return base.ResolveReference(ref).String()
}

func guessTitleFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	base := filepath.Base(u.Path)
	if base != "" && base != "." && base != "/" {
		if ext := filepath.Ext(base); ext != "" {
			base = strings.TrimSuffix(base, ext)
		}
		if base != "" {
			return base
		}
	}
	if u.Host != "" {
		return u.Host
	}
	return raw
}

func guessFileNameFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "stream"
	}
	base := filepath.Base(u.Path)
	if base != "" && base != "." && base != "/" {
		return base
	}
	return u.Host
}

// --- YouTube / yt-dlp ---

func binaryDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

func ytDlpAssetName(goos, goarch string) string {
	switch goos {
	case "windows":
		if goarch == "amd64" {
			return "yt-dlp.exe"
		}
	case "linux":
		switch goarch {
		case "amd64":
			return "yt-dlp_linux"
		case "arm64":
			return "yt-dlp_linux_aarch64"
		}
	case "darwin":
		return "yt-dlp_macos"
	}
	return ""
}

// HasYtDlp checks whether yt-dlp is available on PATH.
func HasYtDlp() bool {
	_, err := exec.LookPath("yt-dlp")
	return err == nil
}

var (
	ytUpdateMu          sync.Mutex
	ytLastUpdateAttempt time.Time
)

func ytDlpExeName() string {
	if runtime.GOOS == "windows" {
		return "yt-dlp.exe"
	}
	return "yt-dlp"
}

func downloadYtDlp(localPath string) error {
	asset := ytDlpAssetName(runtime.GOOS, runtime.GOARCH)
	if asset == "" {
		return fmt.Errorf("авто-загрузка yt-dlp для %s/%s не поддерживается", runtime.GOOS, runtime.GOARCH)
	}
	dlURL := "https://github.com/yt-dlp/yt-dlp/releases/latest/download/" + asset
	client := &http.Client{Timeout: 60 * time.Second}
	req, err := http.NewRequest(http.MethodGet, dlURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "EfireoStreamer-yt-dlp-Bootstrap")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("yt-dlp вернул HTTP %d", resp.StatusCode)
	}

	tmpPath := localPath + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(tmpPath)
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	_ = os.Chmod(tmpPath, 0o755)
	if err := os.Rename(tmpPath, localPath); err != nil {
		// On Windows, os.Rename may fail if destination exists; swap via .bak.
		bakPath := localPath + ".bak"
		_ = os.Remove(bakPath)
		if rerr := os.Rename(localPath, bakPath); rerr == nil {
			if rerr2 := os.Rename(tmpPath, localPath); rerr2 != nil {
				_ = os.Rename(bakPath, localPath)
				_ = os.Remove(tmpPath)
				return rerr2
			}
			_ = os.Remove(bakPath)
			return nil
		}
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// tryAutoUpdateYtDlp updates yt-dlp ONLY after an error (never touches a working
// binary), rate-limited to once every 12 hours.
func tryAutoUpdateYtDlp() bool {
	ytUpdateMu.Lock()
	if !ytLastUpdateAttempt.IsZero() && time.Since(ytLastUpdateAttempt) < ytUpdateCooldown {
		ytUpdateMu.Unlock()
		return false
	}
	ytLastUpdateAttempt = time.Now()
	ytUpdateMu.Unlock()

	if ytDlpAssetName(runtime.GOOS, runtime.GOARCH) != "" {
		localPath := filepath.Join(binaryDir(), ytDlpExeName())
		fmt.Printf("yt-dlp вернул ошибку — обновляю до последней версии (%s) ...\n", localPath)
		if err := downloadYtDlp(localPath); err != nil {
			fmt.Fprintf(os.Stderr, "Предупреждение: не удалось обновить yt-dlp: %v\n", err)
			return false
		}
		fmt.Printf("yt-dlp успешно обновлён: %s\n", localPath)
		return true
	}

	// On Android/iOS/unsupported binary targets, try `yt-dlp -U`.
	fmt.Println("yt-dlp вернул ошибку — пробую обновить через yt-dlp -U ...")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, ytDlpBin(), "-U").Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Предупреждение: yt-dlp -U завершился с ошибкой: %v\n", err)
		return false
	}
	fmt.Println("yt-dlp успешно обновлён.")
	return true
}

// EnsureYtDlp ensures yt-dlp is present in PATH or downloads it into binDir.
func EnsureYtDlp(binDir string) bool {
	if binDir == "" {
		binDir = binaryDir()
	}
	localPath := filepath.Join(binDir, ytDlpExeName())
	if _, err := os.Stat(localPath); err == nil {
		return true
	}
	if HasYtDlp() {
		return true
	}
	if runtime.GOOS == "android" {
		fmt.Fprintln(os.Stderr, "yt-dlp не найден. В Termux установите его командой: pkg install yt-dlp")
		return false
	}
	if runtime.GOOS == "ios" {
		fmt.Fprintln(os.Stderr, "yt-dlp не найден. Установите через pip: pip install yt-dlp")
		return false
	}

	if ytDlpAssetName(runtime.GOOS, runtime.GOARCH) == "" {
		fmt.Fprintf(os.Stderr, "Предупреждение: авто-загрузка yt-dlp для %s/%s не поддерживается.\n", runtime.GOOS, runtime.GOARCH)
		return false
	}

	fmt.Printf("yt-dlp не найден — скачиваю в %s ...\n", binDir)
	if err := downloadYtDlp(localPath); err != nil {
		fmt.Fprintf(os.Stderr, "Предупреждение: не удалось скачать yt-dlp: %v\n", err)
		return false
	}
	fmt.Printf("yt-dlp успешно установлен: %s\n", localPath)
	return true
}

func ytDlpBin() string {
	// Prefer a local binary next to the server executable so on-error updates
	// override an outdated system-wide yt-dlp.
	local := filepath.Join(binaryDir(), ytDlpExeName())
	if _, err := os.Stat(local); err == nil {
		return local
	}
	if p, err := exec.LookPath("yt-dlp"); err == nil {
		return p
	}
	return "yt-dlp"
}

type ytDlpDump struct {
	ID       string       `json:"id"`
	Title    string       `json:"title"`
	Uploader string       `json:"uploader"`
	Channel  string       `json:"channel"`
	Duration float64      `json:"duration"`
	IsLive   bool         `json:"is_live"`
	Webpage  string       `json:"webpage_url"`
	URL      string       `json:"url"`
	Entries  []ytDlpEntry `json:"entries"`
}

type ytDlpEntry struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Uploader string  `json:"uploader"`
	Channel  string  `json:"channel"`
	Duration float64 `json:"duration"`
	IsLive   bool    `json:"is_live"`
	URL      string  `json:"url"`
}

func loadYouTubeURL(rawURL, customTitle string) ([]Track, error) {
	if !EnsureYtDlp(binaryDir()) {
		return nil, errors.New("для YouTube требуется yt-dlp (не удалось найти или скачать)")
	}
	cmd := exec.Command(ytDlpBin(), "--flat-playlist", "--dump-single-json", "--no-warnings", rawURL)
	out, err := cmd.Output()
	if err != nil {
		if tryAutoUpdateYtDlp() {
			out, err = exec.Command(ytDlpBin(), "--flat-playlist", "--dump-single-json", "--no-warnings", rawURL).Output()
		}
		if err != nil {
			return nil, fmt.Errorf("yt-dlp не смог разобрать ссылку: %w", err)
		}
	}

	var dump ytDlpDump
	if err := json.Unmarshal(out, &dump); err != nil {
		return nil, fmt.Errorf("ошибка ответа yt-dlp: %w", err)
	}

	if len(dump.Entries) > 0 {
		tracks := make([]Track, 0, len(dump.Entries))
		for _, e := range dump.Entries {
			vURL := e.URL
			if vURL != "" && !IsRemoteURL(vURL) {
				vURL = "https://www.youtube.com/watch?v=" + vURL
			}
			if vURL == "" && e.ID != "" {
				vURL = "https://www.youtube.com/watch?v=" + e.ID
			}
			if vURL == "" {
				continue
			}
			title := strings.TrimSpace(e.Title)
			if title == "" {
				title = "YouTube Video"
			}
			artist := strings.TrimSpace(e.Uploader)
			if artist == "" {
				artist = strings.TrimSpace(e.Channel)
			}
			if artist == "" {
				artist = "YouTube"
			}
			tracks = append(tracks, Track{
				SourceURL:      vURL,
				IsYouTube:      true,
				IsLive:         e.IsLive,
				FileName:       title,
				Title:          title,
				Artist:         artist,
				Kind:           KindVideo,
				MimeType:       "video/mp4",
				Duration:       e.Duration,
				NeedsTranscode: true,
			})
		}
		if len(tracks) == 0 {
			return nil, errors.New("плейлист YouTube пуст")
		}
		return tracks, nil
	}

	vURL := dump.Webpage
	if vURL == "" {
		vURL = rawURL
	}
	title := strings.TrimSpace(customTitle)
	if title == "" {
		title = strings.TrimSpace(dump.Title)
	}
	if title == "" {
		title = "YouTube Video"
	}
	artist := strings.TrimSpace(dump.Uploader)
	if artist == "" {
		artist = strings.TrimSpace(dump.Channel)
	}
	if artist == "" {
		artist = "YouTube"
	}
	return []Track{{
		SourceURL:      vURL,
		IsYouTube:      true,
		IsLive:         dump.IsLive,
		FileName:       title,
		Title:          title,
		Artist:         artist,
		Kind:           KindVideo,
		MimeType:       "video/mp4",
		Duration:       dump.Duration,
		NeedsTranscode: true,
	}}, nil
}

type ytCacheEntry struct {
	streamURL string
	expiresAt time.Time
}

type ytCacheKey struct {
	url       string
	audioOnly bool
}

var (
	ytCacheMu  sync.Mutex
	ytCache    = make(map[ytCacheKey]ytCacheEntry)
	ytInFlight = make(map[ytCacheKey]bool)
)

// PrewarmYouTubeStreamURL resolves and caches a YouTube stream URL in the
// background if it is not already cached or currently being resolved.
func PrewarmYouTubeStreamURL(videoURL string, audioOnly bool) {
	if !IsYouTubeURL(videoURL) {
		return
	}
	key := ytCacheKey{url: videoURL, audioOnly: audioOnly}
	ytCacheMu.Lock()
	if entry, ok := ytCache[key]; ok && time.Now().Before(entry.expiresAt) {
		ytCacheMu.Unlock()
		return
	}
	if ytInFlight[key] {
		ytCacheMu.Unlock()
		return
	}
	ytInFlight[key] = true
	ytCacheMu.Unlock()

	defer func() {
		ytCacheMu.Lock()
		delete(ytInFlight, key)
		ytCacheMu.Unlock()
	}()
	_, _ = ResolveYouTubeStreamURL(videoURL, audioOnly)
}

// ResolveYouTubeStreamURL returns a direct playable media URL for a YouTube video,
// cached in memory for 15 minutes.
func ResolveYouTubeStreamURL(videoURL string, audioOnly bool) (string, error) {
	key := ytCacheKey{url: videoURL, audioOnly: audioOnly}
	ytCacheMu.Lock()
	if entry, ok := ytCache[key]; ok && time.Now().Before(entry.expiresAt) {
		ytCacheMu.Unlock()
		return entry.streamURL, nil
	}
	ytCacheMu.Unlock()

	if !EnsureYtDlp(binaryDir()) {
		return "", errors.New("yt-dlp недоступен")
	}
	formatSel := "best[ext=mp4]/best"
	if audioOnly {
		formatSel = "bestaudio/best"
	}
	cmd := exec.Command(ytDlpBin(), "-f", formatSel, "-g", "--no-warnings", "--no-playlist", videoURL)
	out, err := cmd.Output()
	if err != nil {
		if tryAutoUpdateYtDlp() {
			out, err = exec.Command(ytDlpBin(), "-f", formatSel, "-g", "--no-warnings", "--no-playlist", videoURL).Output()
		}
		if err != nil {
			return "", fmt.Errorf("yt-dlp -g error: %w", err)
		}
	}
	line := ""
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		t := strings.TrimSpace(sc.Text())
		if IsRemoteURL(t) {
			line = t
			break
		}
	}
	if line == "" {
		return "", errors.New("yt-dlp не вернул прямую ссылку на поток")
	}

	ytCacheMu.Lock()
	ytCache[key] = ytCacheEntry{streamURL: line, expiresAt: time.Now().Add(ytCacheTTL)}
	ytCacheMu.Unlock()
	return line, nil
}
