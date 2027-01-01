package server

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
	"efireostreamer/web"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	eng := player.NewEngine(player.Config{
		Mode: player.ModeMedia,
		Tracks: []media.Track{
			{ID: 0, Title: "Track A", Kind: media.KindAudio, Duration: 120},
			{ID: 1, Title: "Track B", Kind: media.KindAudio, Duration: 120},
		},
		AutoPlay: true,
	})
	t.Cleanup(eng.Close)
	srv := New(Config{
		Engine:                eng,
		StaticFS:              web.StaticFS(),
		HostToken:             "12345678",
		AllowLocalhostControl: true,
		Port:                  8080,
	})
	t.Cleanup(srv.Close)
	return srv
}

func TestTrackRequestVoting(t *testing.T) {
	srv := newTestServer(t)

	post := func(path, body, remoteAddr, clientID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
		req.RemoteAddr = remoteAddr
		if clientID != "" {
			req.Header.Set("X-Client-Id", clientID)
		}
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// Two viewers vote for track 0; one votes for track 1.
	for _, clientID := range []string{"voter-1", "voter-2"} {
		rec := post("/api/requests", `{"trackId":0}`, "198.51.100.7:1234", clientID)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	}
	rec := post("/api/requests", `{"trackId":1}`, "198.51.100.8:1234", "voter-3")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// Votes must appear in the public snapshot.
	req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var snap player.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	votes := map[int]int{}
	for _, r := range snap.Requests {
		votes[r.TrackID] = r.Votes
	}
	if votes[0] != 2 || votes[1] != 1 {
		t.Fatalf("expected votes {0:2, 1:1}, got %+v", votes)
	}

	// Unknown track must be rejected.
	rec = post("/api/requests", `{"trackId":999}`, "198.51.100.9:1234", "voter-4")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown track, got %d", rec.Code)
	}

	// Host approve plays the track for everyone.
	rec = post("/api/host/requests", `{"action":"approve","trackId":1}`, "127.0.0.1:5", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for host approve, got %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.CurrentTrack == nil || snap.CurrentTrack.ID != 1 {
		t.Fatalf("expected track 1 to be playing after approve, got %+v", snap.CurrentTrack)
	}

	// Non-host must not manage requests.
	rec = post("/api/host/requests", `{"action":"clear","trackId":0}`, "198.51.100.9:1234", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-host request management, got %d", rec.Code)
	}
}

func TestPinBruteForceLockout(t *testing.T) {
	srv := newTestServer(t)

	auth := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/control/auth", bytes.NewBufferString(body))
		req.RemoteAddr = "203.0.113.5:40000"
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// Wrong PIN -> 401, and immediately blocks further attempts for 5s.
	rec := auth(`{"token":"00000000"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong PIN, got %d", rec.Code)
	}
	rec = auth(`{"token":"12345678"}`)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after wrong PIN, got %d", rec.Code)
	}

	// Correct PIN from a different IP is not affected.
	req := httptest.NewRequest(http.MethodPost, "/api/control/auth", bytes.NewBufferString(`{"token":"12345678"}`))
	req.RemoteAddr = "203.0.113.6:40001"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for correct PIN from another IP, got %d", rec.Code)
	}
}

func TestCoverEndpoint404ForUnknownTrack(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/cover/999", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown track cover, got %d", rec.Code)
	}
}

func TestManifestAndServiceWorkerServed(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("EfireoStreamer")) {
		t.Fatalf("expected manifest, got code=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/sw.js", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/javascript; charset=utf-8" {
		t.Fatalf("expected sw.js, got code=%d type=%q", rec.Code, rec.Header().Get("Content-Type"))
	}

	req = httptest.NewRequest(http.MethodGet, "/requests", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("Лист голосования")) {
		t.Fatalf("expected /requests page, got code=%d", rec.Code)
	}
}

func TestGrantedViewerCanManageRequests(t *testing.T) {
	eng := player.NewEngine(player.Config{
		Mode: player.ModeMedia,
		Tracks: []media.Track{
			{ID: 0, Title: "A", Kind: media.KindAudio, Duration: 100},
			{ID: 1, Title: "B", Kind: media.KindAudio, Duration: 100},
			{ID: 2, Title: "C", Kind: media.KindAudio, Duration: 100},
		},
		AutoPlay: true,
	})
	defer eng.Close()
	eng.SetViewerControl("granted-1", true)

	srv := New(Config{
		Engine:                eng,
		StaticFS:              web.StaticFS(),
		HostToken:             "12345678",
		AllowLocalhostControl: true,
		Port:                  8080,
	})
	defer srv.Close()

	// Create a request for track 2
	req := httptest.NewRequest(http.MethodPost, "/api/requests", bytes.NewBufferString(`{"trackId":2,"vote":1}`))
	req.RemoteAddr = "198.51.100.20:1234"
	req.Header.Set("X-Client-Id", "viewer-9")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("vote failed: %d", rec.Code)
	}

	// Granted viewer enqueues track 2 next.
	req = httptest.NewRequest(http.MethodPost, "/api/host/requests", bytes.NewBufferString(`{"action":"enqueue","trackId":2}`))
	req.RemoteAddr = "198.51.100.21:1234"
	req.Header.Set("X-Client-Id", "granted-1")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected granted viewer enqueue 200, got %d %s", rec.Code, rec.Body.String())
	}
	var snap player.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Queue) < 2 || snap.Queue[1].ID != 2 {
		t.Fatalf("expected track 2 queued next, got %+v", snap.Queue)
	}
}

func TestSpeedtestEndpoint(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/speedtest?bytes=131072", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.Len() != 131072 {
		t.Fatalf("expected 200 and 131072 bytes, got code=%d len=%d", rec.Code, rec.Body.Len())
	}
}

func TestConstantTimeEqualPINRejectsNullPadding(t *testing.T) {
	if constantTimeEqualPIN("1234", "1234\x00") {
		t.Fatalf("expected different-length PINs with NUL byte not to match")
	}
	if !constantTimeEqualPIN("12345678", "12345678") {
		t.Fatalf("expected identical PINs to match")
	}
}

func TestEnsureSelfSignedTLSRegeneratesOnIPChange(t *testing.T) {
	dir := t.TempDir()
	cert1, err := EnsureSelfSignedTLS(dir, []string{"192.168.1.10"})
	if err != nil {
		t.Fatal(err)
	}
	x1, err := x509.ParseCertificate(cert1.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}

	// Same IP -> reused certificate
	cert2, err := EnsureSelfSignedTLS(dir, []string{"192.168.1.10"})
	if err != nil {
		t.Fatal(err)
	}
	x2, err := x509.ParseCertificate(cert2.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if x1.SerialNumber.Cmp(x2.SerialNumber) != 0 {
		t.Fatalf("expected certificate reuse for unchanged IPs")
	}

	// New IP -> regenerated certificate containing the new IP
	cert3, err := EnsureSelfSignedTLS(dir, []string{"192.168.1.10", "10.0.0.42"})
	if err != nil {
		t.Fatal(err)
	}
	x3, err := x509.ParseCertificate(cert3.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if x1.SerialNumber.Cmp(x3.SerialNumber) == 0 {
		t.Fatalf("expected regenerated certificate when LAN IP changed")
	}
	found := false
	for _, ip := range x3.IPAddresses {
		if ip.Equal(net.ParseIP("10.0.0.42")) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected new cert to include 10.0.0.42, got %+v", x3.IPAddresses)
	}
}

func TestWebSocketHandshakeAndMessages(t *testing.T) {
	srv := newTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()

	addr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	clientKey := "dGhlIHNhbXBsZSBub25jZQ=="
	req := "GET /ws?clientId=ws-test HTTP/1.1\r\n" +
		"Host: " + addr + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + clientKey + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatal(err)
	}

	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		t.Fatalf("expected 101 Switching Protocols, got %q err=%v", statusLine, err)
	}
	sum := sha1.Sum([]byte(clientKey + wsGUID))
	wantAccept := base64.StdEncoding.EncodeToString(sum[:])
	gotAccept := ""
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "sec-websocket-accept:") {
			gotAccept = strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
		}
	}
	if gotAccept != wantAccept {
		t.Fatalf("Sec-WebSocket-Accept mismatch: got %q want %q", gotAccept, wantAccept)
	}

	// Read first text frame (initial state message).
	var hdr [2]byte
	if _, err := br.Read(hdr[:]); err != nil {
		t.Fatal(err)
	}
	if hdr[0]&0x0F != wsOpText {
		t.Fatalf("expected text frame opcode 1, got %d", hdr[0]&0x0F)
	}
	plen := int(hdr[1] & 0x7F)
	if plen == 126 {
		var ext [2]byte
		if _, err := br.Read(ext[:]); err != nil {
			t.Fatal(err)
		}
		plen = int(binary.BigEndian.Uint16(ext[:]))
	}
	payload := make([]byte, plen)
	read := 0
	for read < plen {
		n, err := br.Read(payload[read:])
		if err != nil {
			t.Fatal(err)
		}
		read += n
	}
	var env map[string]any
	if err := json.Unmarshal(payload, &env); err != nil {
		t.Fatalf("invalid WS JSON payload: %v", err)
	}
	if env["type"] != "state" {
		t.Fatalf("expected initial WS message type=state, got %+v", env)
	}
}

func TestWebRTCEndpointDisabledAndWhoAmI(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/whoami", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("whoami failed: %d", rec.Code)
	}
	var info map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if info["webrtcEnabled"] != false {
		t.Fatalf("expected webrtcEnabled=false when hub nil, got %+v", info["webrtcEnabled"])
	}

	req = httptest.NewRequest(http.MethodPost, "/api/webrtc/offer", bytes.NewBufferString(`{"type":"offer","sdp":"v=0"}`))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when WebRTC disabled, got %d", rec.Code)
	}
}

func TestEnsureTLSWithCAPersistsCAAndRotatesLeafOnIPChange(t *testing.T) {
	dir := t.TempDir()
	leaf1, caPEM1, caPath1, err := EnsureTLSWithCA(dir, []string{"192.168.10.5"})
	if err != nil {
		t.Fatal(err)
	}
	if len(caPEM1) == 0 || caPath1 == "" {
		t.Fatalf("expected CA PEM and path")
	}
	if len(leaf1.Certificate) != 2 {
		t.Fatalf("expected leaf+CA chain of length 2, got %d", len(leaf1.Certificate))
	}

	leaf2, caPEM2, _, err := EnsureTLSWithCA(dir, []string{"192.168.10.5", "10.20.30.40"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(caPEM1, caPEM2) {
		t.Fatalf("expected Root CA to persist unchanged across leaf IP rotation")
	}
	x1, err := x509.ParseCertificate(leaf1.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	x2, err := x509.ParseCertificate(leaf2.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	caX, err := x509.ParseCertificate(leaf2.Certificate[1])
	if err != nil {
		t.Fatal(err)
	}
	if x1.SerialNumber.Cmp(x2.SerialNumber) == 0 {
		t.Fatalf("expected leaf cert to rotate on IP change")
	}
	if err := x2.CheckSignatureFrom(caX); err != nil {
		t.Fatalf("expected rotated leaf to be signed by persistent CA: %v", err)
	}
}

func TestCACertAndTLSCheckEndpoints(t *testing.T) {
	eng := player.NewEngine(player.Config{Mode: player.ModeMedia, AutoPlay: false})
	defer eng.Close()
	fakeCA := []byte("-----BEGIN CERTIFICATE-----\nTEST\n-----END CERTIFICATE-----\n")
	srv := New(Config{
		Engine:    eng,
		StaticFS:  web.StaticFS(),
		Port:      8080,
		HTTPSPort: 8443,
		CACertPEM: fakeCA,
	})
	defer srv.Close()

	req := httptest.NewRequest(http.MethodGet, "/ca.crt", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), fakeCA) {
		t.Fatalf("expected /ca.crt 200 with CA bytes, got code=%d len=%d", rec.Code, rec.Body.Len())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/x-x509-ca-cert" {
		t.Fatalf("unexpected Content-Type: %q", ct)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/tls-check", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"ok":true`)) {
		t.Fatalf("unexpected /api/tls-check response: code=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/whoami", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var info map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if info["httpsPort"] != float64(8443) || info["caAvailable"] != true {
		t.Fatalf("unexpected whoami TLS info: %+v", info)
	}
}

func TestDynamicAddURLUploadAndRemove(t *testing.T) {
	srv := newTestServer(t)

	// Mock remote radio stream
	radioSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("Icy-Name", "Mock Radio FM")
		w.WriteHeader(http.StatusOK)
	}))
	defer radioSrv.Close()

	// Add URL as host
	body := `{"url":"` + radioSrv.URL + `/live","playNow":false}`
	req := httptest.NewRequest(http.MethodPost, "/api/host/media/add-url", bytes.NewBufferString(body))
	req.RemoteAddr = "127.0.0.1:50000"
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("add-url failed: %d %s", rec.Code, rec.Body.String())
	}
	var addResp struct {
		Added int             `json:"added"`
		State player.Snapshot `json:"state"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &addResp); err != nil {
		t.Fatal(err)
	}
	if addResp.Added != 1 || len(addResp.State.Queue) != 3 {
		t.Fatalf("expected 1 added and 3 in queue, got added=%d queue=%d", addResp.Added, len(addResp.State.Queue))
	}
	radioID := addResp.State.Queue[2].ID
	if !addResp.State.Queue[2].IsRemote() {
		t.Fatalf("expected added track to be remote: %+v", addResp.State.Queue[2])
	}

	// Upload a local MP3 file via multipart/form-data
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	fw, err := mw.CreateFormFile("files", "uploaded_song.mp3")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte("ID3\x03\x00\x00\x00\x00\x00\x00FAKEAUDIO"))
	_ = mw.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/host/media/upload", &mp)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.RemoteAddr = "127.0.0.1:50000"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload failed: %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &addResp); err != nil {
		t.Fatal(err)
	}
	if addResp.Added != 1 || len(addResp.State.Queue) != 4 {
		t.Fatalf("expected 1 uploaded and 4 in queue, got added=%d queue=%d", addResp.Added, len(addResp.State.Queue))
	}

	// Remove the remote radio track
	req = httptest.NewRequest(http.MethodPost, "/api/host/media/remove", bytes.NewBufferString(`{"trackId":`+string(rune('0'+radioID))+`}`))
	req.RemoteAddr = "127.0.0.1:50000"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("remove failed: %d %s", rec.Code, rec.Body.String())
	}
	var afterSnap player.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &afterSnap); err != nil {
		t.Fatal(err)
	}
	if len(afterSnap.Queue) != 3 {
		t.Fatalf("expected 3 tracks after remove, got %d", len(afterSnap.Queue))
	}
}

func TestAddPathHostOnly(t *testing.T) {
	eng := player.NewEngine(player.Config{
		Mode:     player.ModeMedia,
		Tracks:   []media.Track{{ID: 0, Title: "A", Kind: media.KindAudio, Duration: 60}},
		AutoPlay: true,
	})
	defer eng.Close()
	eng.SetViewerControl("granted-viewer", true)
	srv := New(Config{
		Engine:                eng,
		StaticFS:              web.StaticFS(),
		HostToken:             "12345678",
		AllowLocalhostControl: true,
		Port:                  8080,
	})
	defer srv.Close()

	dir := t.TempDir()
	mp3Path := filepath.Join(dir, "local.mp3")
	if err := os.WriteFile(mp3Path, []byte("ID3\x03\x00\x00\x00\x00\x00\x00DATA"), 0o644); err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{"path": mp3Path})

	// Granted viewer MUST be forbidden from arbitrary server path scanning.
	req := httptest.NewRequest(http.MethodPost, "/api/host/media/add-path", bytes.NewReader(payload))
	req.RemoteAddr = "198.51.100.50:1234"
	req.Header.Set("X-Client-Id", "granted-viewer")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for granted viewer on add-path, got %d", rec.Code)
	}

	// Host (localhost) MUST succeed.
	req = httptest.NewRequest(http.MethodPost, "/api/host/media/add-path", bytes.NewReader(payload))
	req.RemoteAddr = "127.0.0.1:50000"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for host on add-path, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestFSListAndMultiPathHostOnly(t *testing.T) {
	eng := player.NewEngine(player.Config{
		Mode:     player.ModeMedia,
		AutoPlay: true,
	})
	defer eng.Close()
	eng.SetViewerControl("granted-viewer", true)
	srv := New(Config{
		Engine:                eng,
		StaticFS:              web.StaticFS(),
		HostToken:             "12345678",
		AllowLocalhostControl: true,
		Port:                  8080,
	})
	defer srv.Close()

	dir := t.TempDir()
	f1 := filepath.Join(dir, "one.mp3")
	f2 := filepath.Join(dir, "two.mp3")
	ignored := filepath.Join(dir, "notes.pdf")
	if err := os.WriteFile(f1, []byte("ID3\x03\x00\x00\x00\x00\x00\x00A"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("ID3\x03\x00\x00\x00\x00\x00\x00B"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ignored, []byte("PDF"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Non-host (even granted viewer) gets 403 on /api/host/fs/list.
	req := httptest.NewRequest(http.MethodGet, "/api/host/fs/list?path="+dir, nil)
	req.RemoteAddr = "198.51.100.55:1234"
	req.Header.Set("X-Client-Id", "granted-viewer")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-host fs/list, got %d", rec.Code)
	}

	// Host lists directory and sees only supported media files.
	req = httptest.NewRequest(http.MethodGet, "/api/host/fs/list?path="+dir, nil)
	req.RemoteAddr = "127.0.0.1:50000"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for host fs/list, got %d %s", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Entries []fsEntry `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Entries) != 2 {
		t.Fatalf("expected 2 media entries (excluding pdf), got %+v", listResp.Entries)
	}

	// Multi-path add-path adds both files directly with zero upload.
	payload, _ := json.Marshal(map[string]any{"paths": []string{f1, f2}})
	req = httptest.NewRequest(http.MethodPost, "/api/host/media/add-path", bytes.NewReader(payload))
	req.RemoteAddr = "127.0.0.1:50000"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for multi-path add, got %d %s", rec.Code, rec.Body.String())
	}
	var addResp struct {
		Added int             `json:"added"`
		State player.Snapshot `json:"state"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &addResp); err != nil {
		t.Fatal(err)
	}
	if addResp.Added != 2 || len(addResp.State.Queue) != 2 {
		t.Fatalf("expected 2 added and 2 in queue, got added=%d queue=%d", addResp.Added, len(addResp.State.Queue))
	}
}