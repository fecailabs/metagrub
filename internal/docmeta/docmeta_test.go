package docmeta

import (
	"archive/zip"
	"bytes"
	"sort"
	"testing"
)

func zipFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(files[name])); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestDetectSniffsMagicForPDFOLEAndZipFamilies(t *testing.T) {
	if got := Detect("a.pdf", []byte("%PDF-1.7\nrest")); got != KindPDF {
		t.Fatalf("Detect pdf magic = %q, want %q", got, KindPDF)
	}
	ole := []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1, 0x00}
	if got := Detect("a.bin", ole); got != KindOLE {
		t.Fatalf("Detect ole magic = %q, want %q", got, KindOLE)
	}
	docx := zipFixture(t, map[string]string{"word/document.xml": "<w/>"})
	if got := Detect("a.bin", docx); got != KindOOXML {
		t.Fatalf("Detect ooxml zip = %q, want %q", got, KindOOXML)
	}
	odt := zipFixture(t, map[string]string{"content.xml": "<x/>", "meta.xml": "<m/>"})
	if got := Detect("a.bin", odt); got != KindODF {
		t.Fatalf("Detect odf zip = %q, want %q", got, KindODF)
	}
}

func TestDetectFallsBackToExtensionWhenMagicUnknown(t *testing.T) {
	if got := Detect("report.ODT", []byte("plain junk")); got != KindODF {
		t.Fatalf("Detect extension fallback = %q, want %q", got, KindODF)
	}
	if got := Detect("notes.txt", []byte("plain junk")); got != "" {
		t.Fatalf("Detect unsupported extension = %q, want empty", got)
	}
}

func TestExtractRejectsUnsupportedKind(t *testing.T) {
	_, err := Extract("exe", []byte("MZ"))
	if err == nil {
		t.Fatal("Extract exe = nil error, want unsupported kind error")
	}
}

func TestParseTypesAcceptsLowercaseDotFormsAndRejectsUnknown(t *testing.T) {
	got, err := ParseTypes(" PDF, .docx ,odt")
	if err != nil {
		t.Fatalf("ParseTypes valid list: %v", err)
	}
	want := []string{"pdf", "docx", "odt"}
	if len(got) != len(want) {
		t.Fatalf("ParseTypes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ParseTypes = %v, want %v", got, want)
		}
	}
	if _, err := ParseTypes("exe"); err == nil {
		t.Fatal("ParseTypes exe = nil error, want unsupported type error")
	}
	if _, err := ParseTypes("  "); err == nil {
		t.Fatal("ParseTypes blank = nil error, want no types error")
	}
}

func TestSupportedTypesCoversAllEightExtensions(t *testing.T) {
	got := SupportedTypes()
	want := "doc docx odt pdf ppt pptx xls xlsx"
	joined := ""
	for i, ext := range got {
		if i > 0 {
			joined += " "
		}
		joined += ext
	}
	if joined != want {
		t.Fatalf("SupportedTypes = %q, want %q", joined, want)
	}
}
