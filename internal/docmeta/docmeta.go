package docmeta

import (
	"archive/zip"
	"bytes"
	"fmt"
	"path"
	"sort"
	"strings"
)

const (
	KindPDF   = "pdf"
	KindOLE   = "ole"
	KindOOXML = "ooxml"
	KindODF   = "odt"
)

var ExtensionKinds = map[string]string{
	"pdf":  KindPDF,
	"doc":  KindOLE,
	"xls":  KindOLE,
	"ppt":  KindOLE,
	"docx": KindOOXML,
	"xlsx": KindOOXML,
	"pptx": KindOOXML,
	"odt":  KindODF,
}

type Metadata struct {
	Type       string   `json:"type,omitempty"`
	Author     string   `json:"author,omitempty"`
	Producer   string   `json:"producer,omitempty"`
	Creator    string   `json:"creator,omitempty"`
	Title      string   `json:"title,omitempty"`
	Created    string   `json:"created,omitempty"`
	ModifiedBy string   `json:"modifiedBy,omitempty"`
	Generator  string   `json:"generator,omitempty"`
	XMPCreator string   `json:"xmpCreator,omitempty"`
	Emails     []string `json:"emails,omitempty"`
}

type Finding struct {
	URL  string   `json:"url"`
	Type string   `json:"type"`
	Size int64    `json:"bytes"`
	Meta Metadata `json:"meta"`
}

func SupportedTypes() []string {
	out := make([]string, 0, len(ExtensionKinds))
	for ext := range ExtensionKinds {
		out = append(out, ext)
	}
	sort.Strings(out)
	return out
}

func ParseTypes(spec string) ([]string, error) {
	out := []string{}
	for _, part := range strings.Split(spec, ",") {
		part = strings.ToLower(strings.TrimSpace(part))
		part = strings.TrimPrefix(part, ".")
		if part == "" {
			continue
		}
		if _, ok := ExtensionKinds[part]; !ok {
			return nil, fmt.Errorf("unsupported document type %q", part)
		}
		out = append(out, part)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no document types given")
	}
	return out, nil
}

func KindForExt(ext string) string {
	return ExtensionKinds[strings.ToLower(strings.TrimPrefix(ext, "."))]
}

func Detect(name string, data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return KindPDF
	case bytes.HasPrefix(data, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}):
		return KindOLE
	case bytes.HasPrefix(data, []byte("PK\x03\x04")), bytes.HasPrefix(data, []byte("PK\x05\x06")):
		return zipKind(data)
	}
	return KindForExt(path.Ext(name))
}

func zipKind(data []byte) string {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return ""
	}
	hasOfficeParts := false
	hasODFParts := false
	for _, f := range zr.File {
		n := f.Name
		if strings.HasPrefix(n, "word/") || strings.HasPrefix(n, "xl/") || strings.HasPrefix(n, "ppt/") {
			hasOfficeParts = true
		}
		if strings.HasSuffix(n, "meta.xml") || strings.HasSuffix(n, "content.xml") {
			hasODFParts = true
		}
	}
	if hasOfficeParts {
		return KindOOXML
	}
	if hasODFParts {
		return KindODF
	}
	return KindOOXML
}

func Extract(kind string, data []byte) (Metadata, error) {
	switch kind {
	case KindPDF:
		return extractPDF(data), nil
	case KindOLE:
		return extractOLE(data), nil
	case KindOOXML:
		return extractOOXML(data)
	case KindODF:
		return extractODF(data)
	default:
		return Metadata{}, fmt.Errorf("unsupported document kind %q", kind)
	}
}
