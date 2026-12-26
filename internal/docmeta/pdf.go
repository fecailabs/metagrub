package docmeta

import (
	"bytes"
	"compress/zlib"
	"html"
	"io"
	"regexp"
	"strconv"
	"strings"
)

var pdfInfoPattern = regexp.MustCompile(`(?i)/(author|producer|creator|title|creationdate)\s*((?:\(((?:\\.|[^\\)])*)\))|(<[0-9A-Fa-f\s]*>))`)

var pdfStreamPattern = regexp.MustCompile(`stream(\r\n|\r|\n)`)

var pdfLiteralPattern = regexp.MustCompile(`\(((?:\\.|[^\\)])*)\)`)

var xmpCreatorPattern = regexp.MustCompile(`(?s)<dc:creator>(.*?)</dc:creator>`)
var xmpTitlePattern = regexp.MustCompile(`(?s)<dc:title>(.*?)</dc:title>`)
var xmpProducerPattern = regexp.MustCompile(`(?s)<pdf:Producer>(.*?)</pdf:Producer>`)
var xmpToolPattern = regexp.MustCompile(`(?s)<xmp:CreatorTool>(.*?)</xmp:CreatorTool>`)
var rdfLiPattern = regexp.MustCompile(`(?s)<rdf:li[^>]*>(.*?)</rdf:li>`)

type pdfInfo struct {
	author      string
	producer    string
	creator     string
	title       string
	created     string
	xmpCreator  string
	xmpProducer string
	xmpTitle    string
	xmpTool     string
}

func extractPDF(data []byte) Metadata {
	info := scanInfoDict(data)
	scanXMP(data, &info)
	meta := Metadata{Type: KindPDF}
	meta.Author = info.author
	if meta.Author == "" {
		meta.Author = info.xmpCreator
	}
	meta.Producer = info.producer
	if meta.Producer == "" {
		meta.Producer = info.xmpProducer
	}
	meta.Creator = info.creator
	if meta.Creator == "" {
		meta.Creator = info.xmpTool
	}
	meta.Title = info.title
	if meta.Title == "" {
		meta.Title = info.xmpTitle
	}
	meta.Created = info.created
	meta.XMPCreator = info.xmpCreator
	text := pdfText(data) + " " + info.author + " " + info.creator + " " + info.title
	meta.Emails = ExtractEmails(text)
	return meta
}

func scanInfoDict(data []byte) pdfInfo {
	var info pdfInfo
	seen := map[string]bool{}
	for _, m := range pdfInfoPattern.FindAllSubmatch(latinWindow(data), -1) {
		key := strings.ToLower(string(m[1]))
		if seen[key] {
			continue
		}
		var val string
		if len(m[3]) > 0 {
			val = unescapePDFString(string(m[3]))
		} else if len(m[4]) > 0 {
			val = decodeHexPDFString(string(m[4]))
		}
		val = strings.TrimSpace(val)
		if val == "" {
			continue
		}
		seen[key] = true
		switch key {
		case "author":
			info.author = val
		case "producer":
			info.producer = val
		case "creator":
			info.creator = val
		case "title":
			info.title = val
		case "creationdate":
			info.created = val
		}
	}
	return info
}

func scanXMP(data []byte, info *pdfInfo) {
	s := string(data)
	info.xmpCreator = xmpFirstValue(xmpCreatorPattern, s)
	info.xmpTitle = xmpFirstValue(xmpTitlePattern, s)
	if m := xmpProducerPattern.FindStringSubmatch(s); m != nil {
		info.xmpProducer = cleanXMLText(m[1])
	}
	if m := xmpToolPattern.FindStringSubmatch(s); m != nil {
		info.xmpTool = cleanXMLText(m[1])
	}
}

func xmpFirstValue(pattern *regexp.Regexp, s string) string {
	m := pattern.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	if li := rdfLiPattern.FindStringSubmatch(m[1]); li != nil {
		return cleanXMLText(li[1])
	}
	return cleanXMLText(m[1])
}

func cleanXMLText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

func latinWindow(data []byte) []byte {
	out := make([]byte, len(data))
	for i, c := range data {
		if c < 0x20 || c > 0x7E {
			c = ' '
		}
		out[i] = c
	}
	return out
}

func unescapePDFString(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' || i+1 >= len(s) {
			b.WriteByte(c)
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte(8)
		case 'f':
			b.WriteByte(12)
		case '(':
			b.WriteByte('(')
		case ')':
			b.WriteByte(')')
		case '\\':
			b.WriteByte('\\')
		case '\n':
		default:
			if s[i] >= '0' && s[i] <= '7' {
				val := 0
				digits := 0
				j := i
				for ; j < len(s) && s[j] >= '0' && s[j] <= '7' && digits < 3; j, digits = j+1, digits+1 {
					val = val*8 + int(s[j]-'0')
				}
				b.WriteByte(byte(val))
				i = j - 1
			} else {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

func decodeHexPDFString(s string) string {
	var digits []byte
	for _, c := range []byte(s) {
		if isHexDigit(c) {
			digits = append(digits, c)
		}
	}
	if len(digits) < 2 {
		return ""
	}
	out := make([]byte, 0, len(digits)/2)
	for i := 0; i+1 < len(digits); i += 2 {
		v, err := strconv.ParseUint(string(digits[i:i+2]), 16, 8)
		if err != nil {
			break
		}
		out = append(out, byte(v))
	}
	return string(out)
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func pdfStreams(data []byte) [][]byte {
	var out [][]byte
	for _, loc := range pdfStreamPattern.FindAllIndex(data, -1) {
		if loc[0] > 0 && isASCIILetter(data[loc[0]-1]) {
			continue
		}
		bodyStart := loc[1]
		endRel := bytes.Index(data[bodyStart:], []byte("endstream"))
		if endRel < 0 {
			continue
		}
		payload := bytes.TrimRight(data[bodyStart:bodyStart+endRel], "\r\n")
		if len(payload) > 0 {
			out = append(out, payload)
		}
	}
	return out
}

func inflateStream(payload []byte) []byte {
	zr, err := zlib.NewReader(bytes.NewReader(payload))
	if err != nil {
		return payload
	}
	defer zr.Close()
	out, err := io.ReadAll(io.LimitReader(zr, 4*1024*1024))
	if err != nil && len(out) == 0 {
		return payload
	}
	return out
}

func pdfText(data []byte) string {
	var chunks []string
	for _, payload := range pdfStreams(data) {
		body := inflateStream(payload)
		for _, m := range pdfLiteralPattern.FindAllSubmatch(body, -1) {
			chunks = append(chunks, unescapePDFString(string(m[1])))
		}
	}
	return strings.Join(chunks, " ")
}
