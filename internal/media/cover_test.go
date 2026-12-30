package media

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// buildSyntheticMP3 creates a minimal MP3 file with an ID3v2.3 tag containing
// an APIC frame with a PNG payload, plus fake MPEG frames for duration probing.
func buildSyntheticMP3(t *testing.T, path string, pngData []byte) {
	t.Helper()

	// APIC frame payload: encoding(1) + mime(NUL) + pictureType(1) + description(NUL) + data
	var apic bytes.Buffer
	apic.WriteByte(0) // ISO-8859-1 encoding
	apic.WriteString("image/png")
	apic.WriteByte(0)
	apic.WriteByte(3) // picture type: front cover
	apic.WriteByte(0) // empty description terminator
	apic.Write(pngData)
	apicBytes := apic.Bytes()

	// ID3v2.3 header: "ID3" + ver(2) + flags(1) + synchsafe size(4)
	var tag bytes.Buffer
	tag.WriteString("ID3")
	tag.WriteByte(3)
	tag.WriteByte(0)
	tag.WriteByte(0)
	size := len(apicBytes) + 10
	tag.WriteByte(byte((size>>21)&0x7f))
	tag.WriteByte(byte((size>>14)&0x7f))
	tag.WriteByte(byte((size>>7)&0x7f))
	tag.WriteByte(byte(size & 0x7f))
	// Frame header: ID(4) + size(4, big-endian in v2.3) + flags(2)
	var frame bytes.Buffer
	frame.WriteString("APIC")
	var sz [4]byte
	binary.BigEndian.PutUint32(sz[:], uint32(len(apicBytes)))
	frame.Write(sz[:])
	frame.WriteByte(0)
	frame.WriteByte(0)
	frame.Write(apicBytes)
	tag.Write(frame.Bytes())

	// Fake MPEG audio: 128kbps 44.1kHz stereo frame header repeated to give a duration.
	fakeFrame := []byte{0xFF, 0xFB, 0x90, 0x00}
	_ = fakeFrame

	var audio bytes.Buffer
	// Enough bytes for a plausible duration estimate: 1 second at 128kbps = 16000 bytes
	audio.Write(bytes.Repeat(fakeFrame, 4000))

	var out bytes.Buffer
	out.Write(tag.Bytes())
	out.Write(audio.Bytes())
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestExtractCoverFromMP3(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "song.mp3")

	// Minimal valid PNG signature + some payload
	png := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0xAB}, 256)...)
	buildSyntheticMP3(t, path, png)

	data, mime, ok := ExtractCover(path)
	if !ok {
		t.Fatal("expected cover to be extracted")
	}
	if mime != "image/png" {
		t.Fatalf("expected image/png, got %q", mime)
	}
	if !bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("expected PNG magic in extracted data, got %x...", data[:8])
	}
	if len(data) != len(png) {
		t.Fatalf("expected %d bytes, got %d", len(png), len(data))
	}
}

func TestExtractCoverMissing(t *testing.T) {
	dir := t.TempDir()

	// File without any tag
	plain := filepath.Join(dir, "plain.mp3")
	if err := os.WriteFile(plain, bytes.Repeat([]byte{0xFF, 0xFB, 0x90, 0x00}, 100), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := ExtractCover(plain); ok {
		t.Fatal("expected no cover for untagged file")
	}

	// Missing file
	if _, _, ok := ExtractCover(filepath.Join(dir, "nope.mp3")); ok {
		t.Fatal("expected no cover for missing file")
	}

	// Unsupported extension
	other := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(other, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := ExtractCover(other); ok {
		t.Fatal("expected no cover for unsupported extension")
	}
}

func TestExtractCoverFromFLAC(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "song.flac")

	// Build a FLAC file: "fLaC" + STREAMINFO(type 0) + PICTURE(type 6) + padding(type 0, last)
	png := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0xCD}, 128)...)

	var picture bytes.Buffer
	var u32 [4]byte
	binary.BigEndian.PutUint32(u32[:], 3) // picture type: front cover
	picture.Write(u32[:])
	binary.BigEndian.PutUint32(u32[:], uint32(len("image/png")))
	picture.Write(u32[:])
	picture.WriteString("image/png")
	binary.BigEndian.PutUint32(u32[:], 0) // description length
	picture.Write(u32[:])
	for _, v := range []uint32{100, 100, 24, 0} { // w, h, depth, colors
		binary.BigEndian.PutUint32(u32[:], v)
		picture.Write(u32[:])
	}
	binary.BigEndian.PutUint32(u32[:], uint32(len(png)))
	picture.Write(u32[:])
	picture.Write(png)

	var streaminfo bytes.Buffer
	streaminfo.Write(bytes.Repeat([]byte{0}, 34)) // enough for duration probing

	var out bytes.Buffer
	out.WriteString("fLaC")
	// STREAMINFO block (type 0, not last)
	out.WriteByte(0x00)
	out.WriteByte(byte(uint32(streaminfo.Len()) >> 16))
	out.WriteByte(byte(uint32(streaminfo.Len()) >> 8))
	out.WriteByte(byte(streaminfo.Len()))
	out.Write(streaminfo.Bytes())
	// PICTURE block (type 6, last)
	picLen := picture.Len()
	out.WriteByte(0x86)
	out.WriteByte(byte(picLen >> 16))
	out.WriteByte(byte(picLen >> 8))
	out.WriteByte(byte(picLen))
	out.Write(picture.Bytes())

	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	data, mime, ok := ExtractCover(path)
	if !ok {
		t.Fatal("expected cover to be extracted from FLAC")
	}
	if mime != "image/png" {
		t.Fatalf("expected image/png, got %q", mime)
	}
	if !bytes.Equal(data, png) {
		t.Fatal("extracted data does not match embedded PNG")
	}
}