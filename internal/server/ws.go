package server

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	wsGUID        = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	wsMaxMsgBytes = 64 * 1024

	wsOpCont   byte = 0x0
	wsOpText   byte = 0x1
	wsOpBinary byte = 0x2
	wsOpClose  byte = 0x8
	wsOpPing   byte = 0x9
	wsOpPong   byte = 0xA
)

type wsConn struct {
	conn   net.Conn
	br     *bufio.Reader
	wmu    sync.Mutex
	closed bool
}

func upgradeWebSocket(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		http.Error(w, "expected websocket upgrade", http.StatusBadRequest)
		return nil, errors.New("missing Upgrade: websocket")
	}
	connHdr := strings.ToLower(r.Header.Get("Connection"))
	if !strings.Contains(connHdr, "upgrade") {
		http.Error(w, "expected Connection: Upgrade", http.StatusBadRequest)
		return nil, errors.New("missing Connection: Upgrade")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
		return nil, errors.New("missing Sec-WebSocket-Key")
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijacking not supported", http.StatusInternalServerError)
		return nil, errors.New("hijacker unsupported")
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}

	sum := sha1.Sum([]byte(key + wsGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])

	var sb strings.Builder
	sb.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	sb.WriteString("Upgrade: websocket\r\n")
	sb.WriteString("Connection: Upgrade\r\n")
	sb.WriteString("Sec-WebSocket-Accept: ")
	sb.WriteString(accept)
	sb.WriteString("\r\n\r\n")

	if _, err := conn.Write([]byte(sb.String())); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &wsConn{conn: conn, br: rw.Reader}, nil
}

func (c *wsConn) ReadMessage() (byte, []byte, error) {
	var (
		fragOp byte
		buf    []byte
	)
	for {
		op, payload, fin, err := c.readFrame()
		if err != nil {
			return 0, nil, err
		}
		switch op {
		case wsOpPing:
			_ = c.writeFrame(wsOpPong, payload)
			continue
		case wsOpPong:
			continue
		case wsOpClose:
			_ = c.WriteClose()
			return wsOpClose, nil, io.EOF
		case wsOpCont:
			if fragOp == 0 {
				return 0, nil, errors.New("unexpected continuation frame")
			}
			if len(buf)+len(payload) > wsMaxMsgBytes {
				return 0, nil, errors.New("websocket message too large")
			}
			buf = append(buf, payload...)
			if fin {
				return fragOp, buf, nil
			}
		case wsOpText, wsOpBinary:
			if fin {
				return op, payload, nil
			}
			fragOp = op
			buf = append(buf[:0], payload...)
		default:
			return op, payload, nil
		}
	}
}

func (c *wsConn) readFrame() (byte, []byte, bool, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
		return 0, nil, false, err
	}
	fin := (hdr[0] & 0x80) != 0
	op := hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)

	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return 0, nil, false, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return 0, nil, false, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}

	if length > wsMaxMsgBytes {
		return 0, nil, false, errors.New("websocket frame exceeds limit")
	}

	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
			return 0, nil, false, err
		}
	}

	payload := make([]byte, int(length))
	if length > 0 {
		if _, err := io.ReadFull(c.br, payload); err != nil {
			return 0, nil, false, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i%4]
			}
		}
	}
	return op, payload, fin, nil
}

func (c *wsConn) WriteText(data []byte) error {
	return c.writeFrame(wsOpText, data)
}

func (c *wsConn) WriteBinary(data []byte) error {
	return c.writeFrame(wsOpBinary, data)
}

func (c *wsConn) WriteJSON(msgType string, data any) error {
	env := map[string]any{
		"type": msgType,
		"data": data,
	}
	payload, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return c.WriteText(payload)
}

func (c *wsConn) WriteClose() error {
	return c.writeFrame(wsOpClose, nil)
}

func (c *wsConn) writeFrame(op byte, payload []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if c.closed {
		return net.ErrClosed
	}

	n := len(payload)
	var header []byte
	switch {
	case n < 126:
		header = []byte{0x80 | op, byte(n)}
	case n <= 65535:
		header = make([]byte, 4)
		header[0] = 0x80 | op
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
	default:
		header = make([]byte, 10)
		header[0] = 0x80 | op
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
	}

	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

func (c *wsConn) Close() error {
	c.wmu.Lock()
	if c.closed {
		c.wmu.Unlock()
		return nil
	}
	c.closed = true
	c.wmu.Unlock()
	return c.conn.Close()
}

type wsClientMsg struct {
	Type     string   `json:"type"`
	Action   string   `json:"action"`
	Position float64  `json:"position"`
	Delta    float64  `json:"delta"`
	TrackID  int      `json:"trackId"`
	Vote     *int     `json:"vote"`
	Enabled  *bool    `json:"enabled"`
	Mode     string   `json:"mode"`
	Rate     float64  `json:"rate"`
	Volume   *int     `json:"volume"`
	Quality  string   `json:"quality"`
	Duration float64  `json:"duration"`
	Ended    bool     `json:"ended"`
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	ws, err := upgradeWebSocket(w, r)
	if err != nil {
		return
	}
	defer ws.Close()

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

	if err := ws.WriteJSON("state", s.cfg.Engine.Snapshot()); err != nil {
		return
	}
	lastCanControl := isHost || s.cfg.Engine.CanViewerControl(clientID)
	lastTokenless := s.cfg.Engine.TokenlessGranted()
	if err := ws.WriteJSON("permissions", map[string]any{
		"canControl":       lastCanControl,
		"isHost":           isHost,
		"tokenlessGranted": lastTokenless,
	}); err != nil {
		return
	}
	lastViewerVersion := s.cfg.Engine.ViewerVersion()
	if isHostRole {
		if err := ws.WriteJSON("viewers", s.cfg.Engine.ListViewers()); err != nil {
			return
		}
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			op, payload, err := ws.ReadMessage()
			if err != nil {
				return
			}
			if op != wsOpText || len(payload) == 0 {
				continue
			}
			var msg wsClientMsg
			if err := json.Unmarshal(payload, &msg); err != nil {
				continue
			}
			switch msg.Type {
			case "control":
				if !isHost && !s.cfg.Engine.CanViewerControl(clientID) {
					_ = ws.WriteJSON("error", map[string]string{"error": "Нет доступа к управлению эфиром"})
					continue
				}
				req := controlActionReq{
					Action:   msg.Action,
					Position: msg.Position,
					Delta:    msg.Delta,
					TrackID:  msg.TrackID,
					Enabled:  msg.Enabled,
					Mode:     msg.Mode,
					Rate:     msg.Rate,
					Volume:   msg.Volume,
					Quality:  msg.Quality,
				}
				if _, errMsg := s.applyControlAction(req); errMsg != "" {
					_ = ws.WriteJSON("error", map[string]string{"error": errMsg})
				}
			case "vote":
				voteVal := 1
				if msg.Vote != nil {
					voteVal = *msg.Vote
				}
				if _, ok := s.cfg.Engine.CastRequestVote(clientID, msg.TrackID, voteVal); !ok {
					_ = ws.WriteJSON("error", map[string]string{"error": "track not found"})
				}
			case "metadata":
				if msg.Duration > 0 {
					s.cfg.Engine.ReportTrackDuration(msg.TrackID, msg.Duration)
				}
				if msg.Ended {
					s.cfg.Engine.ReportTrackEnded(msg.TrackID)
				}
			case "ping":
				_ = ws.WriteJSON("ping", map[string]int64{"serverTimeMs": time.Now().UnixMilli()})
			}
		}
	}()

	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-done:
			return
		case snap, ok := <-ch:
			if !ok {
				return
			}
			if err := ws.WriteJSON("state", snap); err != nil {
				return
			}
			curCanControl := isHost || s.cfg.Engine.CanViewerControl(clientID)
			curTokenless := s.cfg.Engine.TokenlessGranted()
			if curCanControl != lastCanControl || curTokenless != lastTokenless {
				lastCanControl = curCanControl
				lastTokenless = curTokenless
				if err := ws.WriteJSON("permissions", map[string]any{
					"canControl":       curCanControl,
					"isHost":           isHost,
					"tokenlessGranted": curTokenless,
				}); err != nil {
					return
				}
			}
			if isHostRole {
				vv := s.cfg.Engine.ViewerVersion()
				if vv != lastViewerVersion {
					lastViewerVersion = vv
					if err := ws.WriteJSON("viewers", s.cfg.Engine.ListViewers()); err != nil {
						return
					}
				}
			}
		case <-keepalive.C:
			if err := ws.WriteJSON("ping", map[string]int64{"serverTimeMs": time.Now().UnixMilli()}); err != nil {
				return
			}
		}
	}
}
