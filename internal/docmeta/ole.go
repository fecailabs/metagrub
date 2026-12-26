package docmeta

import (
	"bytes"
	"strings"
	"unicode"
)

var summaryInfoGUID = []byte{0xE0, 0x85, 0x9F, 0xF2, 0xF9, 0x4F, 0x68, 0x10, 0xAB, 0x91, 0x08, 0x00, 0x2B, 0x27, 0xB3, 0xD9}

var oleLabels = []struct {
	key   string
	field string
}{
	{"Last Author", "modifiedBy"},
	{"Author", "author"},
	{"Creator", "creator"},
	{"Producer", "producer"},
	{"Title", "title"},
}

func utf16Encode(s string) []byte {
	out := make([]byte, 0, len(s)*2)
	for _, r := range s {
		if r > 0xFFFF {
			r = '?'
		}
		out = append(out, byte(r), byte(r>>8))
	}
	return out
}

func decodeUTF16Run(b []byte) (string, int) {
	var sb strings.Builder
	i := 0
	for i+1 < len(b) {
		r := rune(uint16(b[i]) | uint16(b[i+1])<<8)
		if r == 0 {
			i += 2
			break
		}
		if !unicode.IsPrint(r) {
			break
		}
		sb.WriteRune(r)
		i += 2
	}
	return sb.String(), i
}

func extractOLE(data []byte) Metadata {
	meta := Metadata{Type: KindOLE}
	guidIdx := bytes.Index(data, summaryInfoGUID)
	if guidIdx < 0 {
		return meta
	}
	windowBase := guidIdx + len(summaryInfoGUID)
	windowLen := len(data) - windowBase
	if windowLen > 4096 {
		windowLen = 4096
	}
	if windowLen <= 0 {
		return meta
	}
	window := make([]byte, windowLen)
	copy(window, data[windowBase:windowBase+windowLen])
	fields := map[string]string{}
	for _, label := range oleLabels {
		needle := utf16Encode(label.key)
		pos := bytes.Index(window, needle)
		if pos < 0 {
			continue
		}
		restStart := pos + len(needle)
		if restStart+1 < len(window) && window[restStart] == 0 && window[restStart+1] == 0 {
			restStart += 2
		}
		val, consumed := decodeUTF16Run(window[restStart:])
		val = strings.TrimSpace(val)
		if val == "" {
			continue
		}
		fields[label.field] = val
		maskEnd := restStart + consumed
		for i := pos; i < maskEnd && i < len(window); i++ {
			window[i] = 0
		}
	}
	meta.Author = fields["author"]
	meta.ModifiedBy = fields["modifiedBy"]
	meta.Creator = fields["creator"]
	meta.Producer = fields["producer"]
	meta.Title = fields["title"]
	return meta
}
