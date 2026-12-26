package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/fecailabs/metagrub/internal/docmeta"
)

func sampleFindings() []docmeta.Finding {
	return []docmeta.Finding{
		{
			URL:  "http://host/files/a.pdf",
			Type: "pdf",
			Size: 1024,
			Meta: docmeta.Metadata{
				Author:   "John Doe",
				Producer: "TestProducer",
				Created:  "D:20240115103000Z",
				Emails:   []string{"jane.roe@example.com"},
			},
		},
		{
			URL:  "http://host/files/b.docx",
			Type: "docx",
			Size: 2048,
			Meta: docmeta.Metadata{
				Author:     "John Doe",
				ModifiedBy: "Bob Jones",
			},
		},
	}
}

func TestFindingsTextPrintsURLTypeAuthorProducerCreatedAndEmails(t *testing.T) {
	out := FindingsText(sampleFindings(), false)
	for _, want := range []string{
		"url:          http://host/files/a.pdf",
		"type:         pdf",
		"bytes:        1024",
		"author:       John Doe",
		"producer:     TestProducer",
		"created:      D:20240115103000Z",
		"emails:       jane.roe@example.com",
		"modified-by:  Bob Jones",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("FindingsText missing %q in output:\n%s", want, out)
		}
	}
	if strings.Count(out, "url:") != 2 {
		t.Fatalf("FindingsText = %q, want two findings blocks", out)
	}
}

func TestFindingsTextEmptyFieldsAreOmitted(t *testing.T) {
	f := []docmeta.Finding{{URL: "http://host/x.pdf", Type: "pdf"}}
	out := FindingsText(f, false)
	if strings.Contains(out, "author") || strings.Contains(out, "emails") {
		t.Fatalf("FindingsText = %q, want empty metadata fields omitted", out)
	}
}

func TestFindingsJSONEncodesEmptySliceAsArrayAndDecodesBack(t *testing.T) {
	raw, err := FindingsJSON(nil)
	if err != nil {
		t.Fatalf("FindingsJSON nil: %v", err)
	}
	if strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("FindingsJSON nil = %q, want []", raw)
	}
	raw, err = FindingsJSON(sampleFindings())
	if err != nil {
		t.Fatalf("FindingsJSON: %v", err)
	}
	got, err := LoadFindings(raw)
	if err != nil {
		t.Fatalf("LoadFindings: %v", err)
	}
	if len(got) != 2 || got[0].Meta.Author != "John Doe" {
		t.Fatalf("round trip = %+v, want two findings with author", got)
	}
}

func TestLoadFindingsAcceptsWrappedObjectAndRejectsJunk(t *testing.T) {
	wrapped := []byte(`{"findings":[{"url":"http://h/x.pdf","type":"pdf","bytes":1,"meta":{"author":"A"}}]}`)
	got, err := LoadFindings(wrapped)
	if err != nil {
		t.Fatalf("LoadFindings wrapped: %v", err)
	}
	if len(got) != 1 || got[0].Meta.Author != "A" {
		t.Fatalf("wrapped = %+v, want one finding", got)
	}
	if _, err := LoadFindings([]byte("not json")); err == nil {
		t.Fatal("LoadFindings junk = nil error, want error")
	}
	var probe map[string]any
	if err := json.Unmarshal(wrapped, &probe); err != nil {
		t.Fatalf("fixture sanity: %v", err)
	}
}

func TestSummaryTextTalliesAuthorsAndProducersSortedByCount(t *testing.T) {
	out := SummaryText(sampleFindings())
	if !strings.Contains(out, "authors:\n  2  John Doe") {
		t.Fatalf("SummaryText author tally wrong:\n%s", out)
	}
	if !strings.Contains(out, "producers:\n  1  TestProducer") {
		t.Fatalf("SummaryText producer tally wrong:\n%s", out)
	}
}

func TestSummaryTextShowsNoneWhenNothingTallied(t *testing.T) {
	out := SummaryText([]docmeta.Finding{{URL: "http://h/x.pdf", Type: "pdf"}})
	if strings.Count(out, "(none)") != 2 {
		t.Fatalf("SummaryText = %q, want two (none) sections", out)
	}
}

func TestSummaryJSONEmitsAuthorAndProducerCounts(t *testing.T) {
	raw, err := SummaryJSON(sampleFindings())
	if err != nil {
		t.Fatalf("SummaryJSON: %v", err)
	}
	var got struct {
		Authors   map[string]int `json:"authors"`
		Producers map[string]int `json:"producers"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode SummaryJSON: %v", err)
	}
	if got.Authors["John Doe"] != 2 {
		t.Fatalf("authors = %v, want John Doe counted twice", got.Authors)
	}
	if got.Producers["TestProducer"] != 1 {
		t.Fatalf("producers = %v, want TestProducer counted once", got.Producers)
	}
}
