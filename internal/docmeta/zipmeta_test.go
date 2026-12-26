package docmeta

import (
	"testing"
)

const corePropsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
<dc:title>Deck</dc:title>
<dc:creator>Alice Smith</dc:creator>
<cp:lastModifiedBy>Bob Jones</cp:lastModifiedBy>
<dcterms:created xsi:type="dcterms:W3CDTF">2024-03-05T09:12:00Z</dcterms:created>
</cp:coreProperties>`

const odtMetaXML = `<?xml version="1.0" encoding="UTF-8"?>
<office:document-meta xmlns:office="urn:oasis:names:tc:opendocument:xmlns:meta:1.0" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:meta="urn:oasis:names:tc:opendocument:xmlns:meta:1.0" office:version="1.3">
<office:meta>
<dc:title>Notes</dc:title>
<dc:creator>Carol White</dc:creator>
<meta:generator>LibreOffice/7.5</meta:generator>
<meta:creation-date>2024-02-01T08:00:00Z</meta:creation-date>
</office:meta>
</office:document-meta>`

func TestOOXMLCorePropsCreatorAndLastModifiedByAreParsed(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"[Content_Types].xml": "<Types/>",
		"docProps/core.xml":   corePropsXML,
		"word/document.xml":   "<w/>",
	})
	meta, err := Extract(KindOOXML, data)
	if err != nil {
		t.Fatalf("Extract ooxml fixture: %v", err)
	}
	if meta.Type != KindOOXML {
		t.Errorf("Type = %q, want %q", meta.Type, KindOOXML)
	}
	if meta.Author != "Alice Smith" {
		t.Errorf("Author = %q, want Alice Smith", meta.Author)
	}
	if meta.ModifiedBy != "Bob Jones" {
		t.Errorf("ModifiedBy = %q, want Bob Jones", meta.ModifiedBy)
	}
	if meta.Created != "2024-03-05T09:12:00Z" {
		t.Errorf("Created = %q, want 2024-03-05T09:12:00Z", meta.Created)
	}
	if meta.Title != "Deck" {
		t.Errorf("Title = %q, want Deck", meta.Title)
	}
}

func TestOOXMLMissingCoreXMLEntryReturnsError(t *testing.T) {
	data := zipFixture(t, map[string]string{"word/document.xml": "<w/>"})
	_, err := Extract(KindOOXML, data)
	if err == nil {
		t.Fatal("Extract without core.xml = nil error, want missing entry error")
	}
}

func TestOOXMLCorruptZipBytesReturnError(t *testing.T) {
	if _, err := Extract(KindOOXML, []byte("PK\x03\x04garbage")); err == nil {
		t.Fatal("Extract corrupt zip = nil error, want error")
	}
}

func TestODTMetaXMLCreatorAndGeneratorAreParsed(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"mimetype":    "application/vnd.oasis.opendocument.text",
		"content.xml": "<office/>",
		"meta.xml":    odtMetaXML,
	})
	meta, err := Extract(KindODF, data)
	if err != nil {
		t.Fatalf("Extract odt fixture: %v", err)
	}
	if meta.Type != KindODF {
		t.Errorf("Type = %q, want %q", meta.Type, KindODF)
	}
	if meta.Author != "Carol White" {
		t.Errorf("Author = %q, want Carol White", meta.Author)
	}
	if meta.Generator != "LibreOffice/7.5" {
		t.Errorf("Generator = %q, want LibreOffice/7.5", meta.Generator)
	}
	if meta.Created != "2024-02-01T08:00:00Z" {
		t.Errorf("Created = %q, want 2024-02-01T08:00:00Z", meta.Created)
	}
	if meta.Title != "Notes" {
		t.Errorf("Title = %q, want Notes", meta.Title)
	}
}
