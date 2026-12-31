package main

import (
	"bytes"
	"testing"
)

func TestTLSNoiseFilterWriter(t *testing.T) {
	var buf bytes.Buffer
	w := tlsNoiseFilterWriter{w: &buf}

	noise := "2026/12/31 14:24:13 http: TLS handshake error from 192.168.8.173:48452: remote error: tls: unknown certificate\n"
	n, err := w.Write([]byte(noise))
	if err != nil || n != len(noise) {
		t.Fatalf("expected suppressed write to return (%d, nil), got (%d, %v)", len(noise), n, err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected TLS handshake error to be suppressed, got %q", buf.String())
	}

	realErr := "2026/12/31 14:24:14 http: panic serving 192.168.8.173:1234: boom\n"
	n, err = w.Write([]byte(realErr))
	if err != nil || n != len(realErr) {
		t.Fatalf("expected real error write to return (%d, nil), got (%d, %v)", len(realErr), n, err)
	}
	if buf.String() != realErr {
		t.Fatalf("expected real error %q, got %q", realErr, buf.String())
	}
}
