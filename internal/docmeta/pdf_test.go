package docmeta

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"strings"
	"testing"
)

const xmpPacket = `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
<rdf:Description rdf:about="">
<dc:creator><rdf:Seq><rdf:li>Jane Roe</rdf:li></rdf:Seq></dc:creator>
</rdf:Description>
</rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>
`

func buildFixturePDF(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	b.WriteString("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	b.WriteString("2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n")
	b.WriteString("3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>\nendobj\n")
	stream := "BT /F1 12 Tf (Contact jane.roe@example.com for details) Tj ET\n"
	fmt.Fprintf(&b, "4 0 obj\n<< /Length %d >>\nstream\n%sendstream\nendobj\n", len(stream), stream)
	b.WriteString("5 0 obj\n<< /Author (John Doe) /Producer (TestProducer) /Creator (TestCreator) /Title (Quarterly Report) /CreationDate (D:20240115103000Z) >>\nendobj\n")
	b.WriteString(xmpPacket)
	b.WriteString("trailer\n<< /Size 6 /Root 1 0 R /Info 5 0 R >>\n%%EOF\n")
	return b.Bytes()
}

func TestPDFExtractsInfoDictAndXMPCreatorFieldsExactly(t *testing.T) {
	meta, err := Extract(KindPDF, buildFixturePDF(t))
	if err != nil {
		t.Fatalf("Extract pdf fixture: %v", err)
	}
	if meta.Type != KindPDF {
		t.Fatalf("Type = %q, want %q", meta.Type, KindPDF)
	}
	if meta.Author != "John Doe" {
		t.Errorf("Author = %q, want John Doe", meta.Author)
	}
	if meta.Producer != "TestProducer" {
		t.Errorf("Producer = %q, want TestProducer", meta.Producer)
	}
	if meta.Creator != "TestCreator" {
		t.Errorf("Creator = %q, want TestCreator", meta.Creator)
	}
	if meta.Title != "Quarterly Report" {
		t.Errorf("Title = %q, want Quarterly Report", meta.Title)
	}
	if meta.Created != "D:20240115103000Z" {
		t.Errorf("Created = %q, want D:20240115103000Z", meta.Created)
	}
	if meta.XMPCreator != "Jane Roe" {
		t.Errorf("XMPCreator = %q, want Jane Roe", meta.XMPCreator)
	}
	if len(meta.Emails) != 1 || meta.Emails[0] != "jane.roe@example.com" {
		t.Errorf("Emails = %v, want [jane.roe@example.com]", meta.Emails)
	}
}

func TestPDFUnescapesEscapedParensInsideAuthorString(t *testing.T) {
	raw := "%PDF-1.4\n1 0 obj\n<< /Author (Doe \\(External\\)) /Title (Q\\\\Report \\(draft\\)) >>\nendobj\n%%EOF\n"
	meta, err := Extract(KindPDF, []byte(raw))
	if err != nil {
		t.Fatalf("Extract escaped parens fixture: %v", err)
	}
	if meta.Author != "Doe (External)" {
		t.Errorf("Author = %q, want Doe (External)", meta.Author)
	}
	if meta.Title != `Q\Report (draft)` {
		t.Errorf("Title = %q, want Q\\Report (draft)", meta.Title)
	}
}

func TestPDFEmailsFoundInsideFlateCompressedContentStream(t *testing.T) {
	var raw bytes.Buffer
	zw := zlib.NewWriter(&raw)
	content := "BT /F1 10 Tf (Reach alice@corp.example or bob.smith@corp.example) Tj ET\n"
	zw.Write([]byte(content))
	zw.Close()
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	fmt.Fprintf(&b, "1 0 obj\n<< /Length %d /Filter /FlateDecode >>\nstream\n", raw.Len())
	b.Write(raw.Bytes())
	b.WriteString("\nendstream\nendobj\n%%EOF\n")
	meta, err := Extract(KindPDF, b.Bytes())
	if err != nil {
		t.Fatalf("Extract flate fixture: %v", err)
	}
	want := []string{"alice@corp.example", "bob.smith@corp.example"}
	if len(meta.Emails) != len(want) {
		t.Fatalf("Emails = %v, want %v", meta.Emails, want)
	}
	for i, w := range want {
		if meta.Emails[i] != w {
			t.Fatalf("Emails = %v, want %v", meta.Emails, want)
		}
	}
}

func TestPDFXMPFillsAuthorWhenInfoDictIsMissing(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	b.WriteString(xmpPacket)
	b.WriteString("%%EOF\n")
	meta, err := Extract(KindPDF, b.Bytes())
	if err != nil {
		t.Fatalf("Extract xmp only fixture: %v", err)
	}
	if meta.Author != "Jane Roe" {
		t.Errorf("Author = %q, want Jane Roe from XMP dc:creator", meta.Author)
	}
	if meta.XMPCreator != "Jane Roe" {
		t.Errorf("XMPCreator = %q, want Jane Roe", meta.XMPCreator)
	}
	if meta.Producer != "" || meta.Created != "" {
		t.Errorf("Producer/Created = %q/%q, want empty", meta.Producer, meta.Created)
	}
}

func TestPDFHexEncodedInfoStringValueIsDecoded(t *testing.T) {
	hex := "<53756D6D6974>"
	raw := "%PDF-1.4\n1 0 obj\n<< /Producer " + hex + " >>\nendobj\n%%EOF\n"
	meta, err := Extract(KindPDF, []byte(raw))
	if err != nil {
		t.Fatalf("Extract hex fixture: %v", err)
	}
	if meta.Producer != "Summit" {
		t.Errorf("Producer = %q, want Summit", meta.Producer)
	}
}

func TestPDFInfoScanIgnoresBinaryNoiseAroundKeys(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	b.Write(bytes.Repeat([]byte{0x00, 0xFF, 0x7F, 0x80}, 32))
	b.WriteString("1 0 obj\n<< /Producer (NoisyProducer) >>\nendobj\n")
	b.Write(bytes.Repeat([]byte{0x01, 0xFE, 0x10}, 32))
	b.WriteString("%%EOF\n")
	meta, err := Extract(KindPDF, b.Bytes())
	if err != nil {
		t.Fatalf("Extract noisy fixture: %v", err)
	}
	if meta.Producer != "NoisyProducer" {
		t.Errorf("Producer = %q, want NoisyProducer", meta.Producer)
	}
	if !strings.Contains(string(buildFixturePDF(t)), "jane.roe@example.com") {
		t.Fatal("fixture sanity check failed")
	}
}
