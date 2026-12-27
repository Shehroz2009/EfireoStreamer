package server

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"
)

func makeMP4Box(boxType string, payload []byte) []byte {
	total := uint32(8 + len(payload))
	buf := make([]byte, total)
	binary.BigEndian.PutUint32(buf[0:4], total)
	copy(buf[4:8], boxType)
	copy(buf[8:], payload)
	return buf
}

func TestInsertRealTimeFlag(t *testing.T) {
	args := []string{"-hide_banner", "-loglevel", "error", "-ss", "10.00", "-i", "/tmp/a.mp4", "-f", "mp4", "pipe:1"}
	got := insertRealTimeFlag(args)
	if len(got) != len(args)+1 {
		t.Fatalf("expected %d args, got %d", len(args)+1, len(got))
	}
	if got[5] != "-re" || got[6] != "-i" {
		t.Fatalf("expected -re right before -i, got %v", got)
	}
}

func TestSharedTranscodeMP4InitAndFanOut(t *testing.T) {
	ftyp := makeMP4Box("ftyp", []byte("isom"))
	moov := makeMP4Box("moov", []byte("meta"))
	moof1 := makeMP4Box("moof", []byte("m1"))
	mdat1 := makeMP4Box("mdat", []byte("d1"))
	moof2 := makeMP4Box("moof", []byte("m2"))
	mdat2 := makeMP4Box("mdat", []byte("d2"))

	var stream bytes.Buffer
	stream.Write(ftyp)
	stream.Write(moov)
	stream.Write(moof1)
	stream.Write(mdat1)

	s := newSharedTranscode(0, true, nil)
	go s.readMP4Boxes(&stream)

	// Wait for readMP4Boxes to finish processing init segment and moof1+mdat1.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.RLock()
		ready := s.initReady && len(s.lastFragment) > 0
		s.mu.RUnlock()
		if ready {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Late-joining viewer should receive ftyp+moov init segment and latest complete fragment.
	ch1, initSeg, frag1, err := s.subscribe(ctx)
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	defer s.unsubscribe(ch1)

	wantInit := append(append([]byte{}, ftyp...), moov...)
	if !bytes.Equal(initSeg, wantInit) {
		t.Fatalf("unexpected init segment: got %x want %x", initSeg, wantInit)
	}
	wantFrag1 := append(append([]byte{}, moof1...), mdat1...)
	if !bytes.Equal(frag1, wantFrag1) {
		t.Fatalf("first viewer expected cached moof1+mdat1, got %x want %x", frag1, wantFrag1)
	}

	// A second late-joining viewer should get both init segment and latest complete fragment.
	ch2, init2, frag2, err := s.subscribe(ctx)
	if err != nil {
		t.Fatalf("second subscribe failed: %v", err)
	}
	defer s.unsubscribe(ch2)

	if !bytes.Equal(init2, wantInit) {
		t.Fatalf("second viewer init mismatch")
	}
	if !bytes.Equal(frag2, wantFrag1) {
		t.Fatalf("second viewer expected cached moof1+mdat1, got %x want %x", frag2, wantFrag1)
	}

	// Broadcast a live fragment and verify both subscribers receive it.
	live := append(append([]byte{}, moof2...), mdat2...)
	s.broadcast(live)

	for i, ch := range []chan []byte{ch1, ch2} {
		select {
		case got := <-ch:
			if !bytes.Equal(got, live) {
				t.Fatalf("sub %d got %x want %x", i+1, got, live)
			}
		case <-time.After(time.Second):
			t.Fatalf("sub %d timed out waiting for live chunk", i+1)
		}
	}
}
