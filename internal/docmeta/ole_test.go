package docmeta

import (
	"bytes"
	"testing"
)

var oleHeader = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

func oleFixture(parts ...[]byte) []byte {
	var buf bytes.Buffer
	buf.Write(oleHeader)
	buf.Write(bytes.Repeat([]byte{0xFE, 0xFF}, 8))
	for _, p := range parts {
		buf.Write(p)
	}
	return buf.Bytes()
}

func TestOLEHeuristicExtractsUTF16AuthorAdjacentToSummaryInformationGUID(t *testing.T) {
	data := oleFixture(
		summaryInfoGUID,
		[]byte{0x01, 0x00, 0x00, 0x00},
		utf16Encode("Author"),
		[]byte{0x00, 0x00},
		utf16Encode("Eve Perkins"),
		[]byte{0x00, 0x00},
	)
	meta, err := Extract(KindOLE, data)
	if err != nil {
		t.Fatalf("Extract ole fixture: %v", err)
	}
	if meta.Type != KindOLE {
		t.Errorf("Type = %q, want %q", meta.Type, KindOLE)
	}
	if meta.Author != "Eve Perkins" {
		t.Errorf("Author = %q, want Eve Perkins", meta.Author)
	}
}

func TestOLEHeuristicLongestLabelWinsSoLastAuthorDoesNotShadowAuthor(t *testing.T) {
	data := oleFixture(
		summaryInfoGUID,
		utf16Encode("Last Author"), []byte{0x00, 0x00}, utf16Encode("Bob Old"), []byte{0x00, 0x00},
		utf16Encode("Author"), []byte{0x00, 0x00}, utf16Encode("Eve Perkins"), []byte{0x00, 0x00},
	)
	meta, err := Extract(KindOLE, data)
	if err != nil {
		t.Fatalf("Extract ole labels fixture: %v", err)
	}
	if meta.Author != "Eve Perkins" {
		t.Errorf("Author = %q, want Eve Perkins not the Last Author value", meta.Author)
	}
	if meta.ModifiedBy != "Bob Old" {
		t.Errorf("ModifiedBy = %q, want Bob Old", meta.ModifiedBy)
	}
}

func TestOLEHeuristicReadsAdjacentProducerAndTitleStrings(t *testing.T) {
	data := oleFixture(
		summaryInfoGUID,
		utf16Encode("Producer"), []byte{0x00, 0x00}, utf16Encode("OleWorks 4.2"), []byte{0x00, 0x00},
		utf16Encode("Title"), []byte{0x00, 0x00}, utf16Encode("Plan"), []byte{0x00, 0x00},
	)
	meta, err := Extract(KindOLE, data)
	if err != nil {
		t.Fatalf("Extract ole fields fixture: %v", err)
	}
	if meta.Producer != "OleWorks 4.2" {
		t.Errorf("Producer = %q, want OleWorks 4.2", meta.Producer)
	}
	if meta.Title != "Plan" {
		t.Errorf("Title = %q, want Plan", meta.Title)
	}
}

func TestOLEHeuristicReturnsEmptyMetadataWithoutGUIDPresent(t *testing.T) {
	data := oleFixture(utf16Encode("Author"), []byte{0x00, 0x00}, utf16Encode("Nobody"))
	meta, err := Extract(KindOLE, data)
	if err != nil {
		t.Fatalf("Extract ole without guid: %v", err)
	}
	if meta.Author != "" || meta.Producer != "" || meta.Title != "" {
		t.Fatalf("Metadata = %+v, want all empty without SummaryInformation GUID", meta)
	}
}

func TestOLEHeuristicStopsValueRunAtBinaryGarbage(t *testing.T) {
	data := oleFixture(
		summaryInfoGUID,
		utf16Encode("Author"), []byte{0x00, 0x00},
		utf16Encode("Ann"), []byte{0x01, 0x00, 0x02, 0x00},
	)
	meta, err := Extract(KindOLE, data)
	if err != nil {
		t.Fatalf("Extract ole garbage fixture: %v", err)
	}
	if meta.Author != "Ann" {
		t.Errorf("Author = %q, want Ann with run stopped at non printable pair", meta.Author)
	}
}
