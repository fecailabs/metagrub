package docmeta

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

type ooxmlCore struct {
	Title          string `xml:"title"`
	Subject        string `xml:"subject"`
	Creator        string `xml:"creator"`
	LastModifiedBy string `xml:"lastModifiedBy"`
	Created        string `xml:"created"`
	Modified       string `xml:"modified"`
}

type odfMetaBody struct {
	Creator      string `xml:"creator"`
	Generator    string `xml:"generator"`
	Title        string `xml:"title"`
	CreationDate string `xml:"creation-date"`
}

type odfMeta struct {
	Meta odfMetaBody `xml:"meta"`
}

func zipEntry(data []byte, name string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var suffixHit *zip.File
	for _, f := range zr.File {
		if f.Name == name {
			return readZipFile(f)
		}
		if strings.HasSuffix(f.Name, "/"+name) {
			suffixHit = f
		}
	}
	if suffixHit != nil {
		return readZipFile(suffixHit)
	}
	return nil, fmt.Errorf("zip entry %q not found", name)
}

func readZipFile(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func extractOOXML(data []byte) (Metadata, error) {
	raw, err := zipEntry(data, "core.xml")
	if err != nil {
		return Metadata{}, err
	}
	var core ooxmlCore
	if err := xml.Unmarshal(raw, &core); err != nil {
		return Metadata{}, err
	}
	meta := Metadata{Type: KindOOXML}
	meta.Author = strings.TrimSpace(core.Creator)
	meta.ModifiedBy = strings.TrimSpace(core.LastModifiedBy)
	meta.Created = strings.TrimSpace(core.Created)
	meta.Title = strings.TrimSpace(core.Title)
	meta.Creator = strings.TrimSpace(core.Creator)
	return meta, nil
}

func extractODF(data []byte) (Metadata, error) {
	raw, err := zipEntry(data, "meta.xml")
	if err != nil {
		return Metadata{}, err
	}
	var doc odfMeta
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return Metadata{}, err
	}
	meta := Metadata{Type: KindODF}
	meta.Author = strings.TrimSpace(doc.Meta.Creator)
	meta.Generator = strings.TrimSpace(doc.Meta.Generator)
	meta.Created = strings.TrimSpace(doc.Meta.CreationDate)
	meta.Title = strings.TrimSpace(doc.Meta.Title)
	return meta, nil
}
