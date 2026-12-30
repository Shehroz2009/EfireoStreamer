package media

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"strings"
)

// maxCoverBytes caps a single embedded cover image we are willing to load (10 MB).
const maxCoverBytes = 10 << 20

// ExtractCover returns embedded cover art for a media file, if present.
// Supports MP3 (ID3v2 APIC), MP4/M4A/MOV (covr), and FLAC (PICTURE block).
// Returns image bytes and a MIME type ("image/jpeg", "image/png", ...).
func ExtractCover(path string) ([]byte, string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", false
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.Size() <= 0 {
		return nil, "", false
	}

	ext := strings.ToLower(extOf(path))
	switch ext {
	case ".mp3":
		return extractID3Cover(f)
	case ".mp4", ".m4a", ".m4v", ".mov":
		return extractMP4Cover(f, info.Size())
	case ".flac":
		return extractFLACCover(f)
	default:
		return nil, "", false
	}
}

func extOf(path string) string {
	idx := strings.LastIndexByte(path, '.')
	if idx < 0 {
		return ""
	}
	return path[idx:]
}

// --- MP3 / ID3v2 ---

func extractID3Cover(f *os.File) ([]byte, string, bool) {
	var hdr [10]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil || string(hdr[0:3]) != "ID3" {
		return nil, "", false
	}
	verMajor := hdr[3]
	tagSize := int64(hdr[6]&0x7f)<<21 | int64(hdr[7]&0x7f)<<14 | int64(hdr[8]&0x7f)<<7 | int64(hdr[9]&0x7f)
	if tagSize <= 0 || tagSize > maxCoverBytes || tagSize > 16<<20 {
		return nil, "", false
	}
	tag := make([]byte, tagSize)
	if _, err := io.ReadFull(f, tag); err != nil {
		return nil, "", false
	}

	pos := 0
	for pos+10 <= len(tag) {
		frameID := string(tag[pos : pos+4])
		if frameID[0] == 0 {
			break
		}
		if !isID3FrameID(frameID) {
			break
		}
		var frameSize int
		if verMajor == 4 {
			// Synchsafe size: each byte contributes 7 bits.
			frameSize = int(tag[pos+4]&0x7f)<<21 | int(tag[pos+5]&0x7f)<<14 | int(tag[pos+6]&0x7f)<<7 | int(tag[pos+7]&0x7f)
		} else {
			frameSize = int(binary.BigEndian.Uint32(tag[pos+4 : pos+8]))
		}
		pos += 10
		if frameSize <= 0 || pos+frameSize > len(tag) {
			break
		}
		payload := tag[pos : pos+frameSize]
		pos += frameSize

		if frameID == "APIC" || frameID == "PIC" { // PIC = ID3v2.2 3-char ID
			if data, mime, ok := parseAPIC(payload, verMajor); ok {
				return data, mime, true
			}
		}
	}
	return nil, "", false
}

func isID3FrameID(id string) bool {
	if len(id) < 3 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		return false
	}
	return true
}

// parseAPIC decodes an APIC (v2.3/v2.4) or PIC (v2.2) frame payload.
func parseAPIC(payload []byte, verMajor byte) ([]byte, string, bool) {
	if len(payload) < 4 {
		return nil, "", false
	}
	if verMajor == 2 {
		// PIC: 1-byte encoding, 3-char image format, 1-byte picture type, description, then data.
		fmt3 := string(payload[1:4])
		data, ok := skipDescription(payload[5:], payload[0])
		if !ok {
			return nil, "", false
		}
		return data, mimeFromPictureType(fmt3), true
	}
	// APIC v2.3/v2.4: text encoding, MIME string (ISO-8859-1, NUL-terminated),
	// picture type byte, description (NUL-terminated per encoding), then image data.
	enc := payload[0]
	rest := payload[1:]
	nul := bytes.IndexByte(rest, 0)
	if nul < 0 {
		return nil, "", false
	}
	mime := strings.TrimSpace(string(rest[:nul]))
	after := rest[nul+1:]
	if len(after) < 1 {
		return nil, "", false
	}
	// after[0] = picture type; description follows.
	data, ok := skipDescription(after[1:], enc)
	if !ok {
		return nil, "", false
	}
	if mime == "" {
		mime = mimeFromMagic(data)
	}
	return data, normalizeImageMIME(mime), true
}

// skipDescription removes the picture-type-adjacent description string from the front
// of payload, returning the remaining image bytes.
func skipDescription(payload []byte, enc byte) ([]byte, bool) {
	if len(payload) == 0 {
		return nil, false
	}
	switch enc {
	case 1, 2: // UTF-16 with/without BOM: description ends at double-NUL
		for i := 0; i+1 < len(payload); i += 2 {
			if payload[i] == 0 && payload[i+1] == 0 {
				return payload[i+2:], true
			}
		}
		return nil, false
	default: // 0, 3: single NUL terminator
		if idx := bytes.IndexByte(payload, 0); idx >= 0 {
			return payload[idx+1:], true
		}
		return nil, false
	}
}

func mimeFromPictureType(fmt3 string) string {
	switch strings.ToUpper(strings.TrimSpace(fmt3)) {
	case "PNG":
		return "image/png"
	case "JPG", "JPEG":
		return "image/jpeg"
	case "GIF":
		return "image/gif"
	default:
		return ""
	}
}

func normalizeImageMIME(mime string) string {
	m := strings.ToLower(strings.TrimSpace(mime))
	switch {
	case strings.Contains(m, "png"):
		return "image/png"
	case strings.Contains(m, "gif"):
		return "image/gif"
	case strings.Contains(m, "webp"):
		return "image/webp"
	case strings.Contains(m, "bmp"):
		return "image/bmp"
	default:
		if m == "" {
			return "image/jpeg"
		}
		return m
	}
}

func mimeFromMagic(data []byte) string {
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "image/png"
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}
	return "image/jpeg"
}

// --- MP4 / M4A (covr box) ---

func extractMP4Cover(f *os.File, size int64) ([]byte, string, bool) {
	data, mime := scanMP4ForCovr(f, 0, size, 0)
	if data == nil {
		return nil, "", false
	}
	if len(data) > maxCoverBytes {
		data = data[:maxCoverBytes]
	}
	return data, mime, true
}

func scanMP4ForCovr(f *os.File, offset, end int64, depth int) ([]byte, string) {
	if depth > 4 || offset+8 > end {
		return nil, ""
	}
	var hdr [8]byte
	for offset+8 <= end {
		if _, err := f.ReadAt(hdr[:], offset); err != nil {
			return nil, ""
		}
		boxSize := int64(binary.BigEndian.Uint32(hdr[0:4]))
		boxType := string(hdr[4:8])
		headerLen := int64(8)

		if boxSize == 1 {
			var ext [8]byte
			if _, err := f.ReadAt(ext[:], offset+8); err != nil {
				return nil, ""
			}
			boxSize = int64(binary.BigEndian.Uint64(ext[:]))
			headerLen = 16
		} else if boxSize == 0 {
			boxSize = end - offset
		}
		if boxSize < headerLen || offset+boxSize > end {
			return nil, ""
		}

		switch boxType {
		case "moov", "udta":
			if data, mime := scanMP4ForCovr(f, offset+headerLen, offset+boxSize, depth+1); data != nil {
				return data, mime
			}
		case "covr":
			buf := make([]byte, boxSize-headerLen)
			if _, err := f.ReadAt(buf, offset+headerLen); err != nil {
				return nil, ""
			}
			// covr payload may be prefixed with a few zero/placeholder bytes
			// before the actual image magic; locate it.
			if start := findImageMagic(buf); start >= 0 {
				return buf[start:], mimeFromMagic(buf[start:])
			}
			return buf, "image/jpeg"
		}
		offset += boxSize
	}
	return nil, ""
}

func findImageMagic(buf []byte) int {
	if idx := bytes.Index(buf, []byte{0xFF, 0xD8, 0xFF}); idx >= 0 {
		return idx
	}
	if idx := bytes.Index(buf, []byte{0x89, 'P', 'N', 'G'}); idx >= 0 {
		return idx
	}
	if idx := bytes.Index(buf, []byte("GIF8")); idx >= 0 {
		return idx
	}
	if idx := bytes.Index(buf, []byte("RIFF")); idx >= 0 {
		return idx
	}
	return -1
}

// --- FLAC (PICTURE block, type 6) ---

func extractFLACCover(f *os.File) ([]byte, string, bool) {
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil || string(magic[:]) != "fLaC" {
		return nil, "", false
	}
	for {
		var hdr [4]byte
		if _, err := io.ReadFull(f, hdr[:]); err != nil {
			return nil, "", false
		}
		isLast := (hdr[0] & 0x80) != 0
		blockType := hdr[0] & 0x7f
		blockLen := int(hdr[1])<<16 | int(hdr[2])<<8 | int(hdr[3])

		if blockType == 6 && blockLen >= 32 && blockLen <= maxCoverBytes { // PICTURE
			buf := make([]byte, blockLen)
			if _, err := io.ReadFull(f, buf); err != nil {
				return nil, "", false
			}
			// Layout: uint32 type, uint32 mimeLen, mime, uint32 descLen, desc(UTF-8),
			// uint32 w, uint32 h, uint32 depth, uint32 colors, uint32 dataLen, data
			pos := 4
			mimeLen := int(binary.BigEndian.Uint32(buf[pos : pos+4]))
			pos += 4
			if mimeLen < 0 || pos+mimeLen+4 > len(buf) {
				return nil, "", false
			}
			mime := strings.TrimSpace(string(buf[pos : pos+mimeLen]))
			pos += mimeLen
			descLen := int(binary.BigEndian.Uint32(buf[pos : pos+4]))
			pos += 4
			if descLen < 0 || pos+descLen+20 > len(buf) {
				return nil, "", false
			}
			pos += descLen + 16 // desc + w/h/depth/colors (4*uint32)
			dataLen := int(binary.BigEndian.Uint32(buf[pos : pos+4]))
			pos += 4
			if dataLen <= 0 || pos+dataLen > len(buf) {
				return nil, "", false
			}
			data := buf[pos : pos+dataLen]
			if mime == "" {
				mime = mimeFromMagic(data)
			}
			return data, normalizeImageMIME(mime), true
		}

		if isLast {
			return nil, "", false
		}
		if _, err := f.Seek(int64(blockLen), io.SeekCurrent); err != nil {
			return nil, "", false
		}
	}
}