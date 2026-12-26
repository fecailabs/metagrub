package cli

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fecailabs/metagrub/internal/docmeta"
)

func cliZipOne(t *testing.T, name, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write([]byte(body)); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func cliCrawlServer(t *testing.T) *httptest.Server {
	t.Helper()
	core := `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:creator>Dana Fox</dc:creator></cp:coreProperties>`
	mux := http.NewServeMux()
	mux.HandleFunc("/index.html", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body><a href="/doc1.pdf">one</a><a href="/sub/inner.html">two</a><a href="/doc2.docx">three</a></body></html>`)
	})
	mux.HandleFunc("/sub/inner.html", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body><a href="/doc3.odt">four</a></body></html>`)
	})
	mux.HandleFunc("/doc1.pdf", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("%PDF-1.4\n1 0 obj\n<< /Author (John Doe) /Producer (WebProducer) >>\nendobj\n%%EOF\n"))
	})
	mux.HandleFunc("/doc2.docx", func(w http.ResponseWriter, r *http.Request) {
		w.Write(cliZipOne(t, "docProps/core.xml", core))
	})
	mux.HandleFunc("/doc3.odt", func(w http.ResponseWriter, r *http.Request) {
		meta := `<office:document-meta xmlns:office="urn:oasis:names:tc:opendocument:xmlns:meta:1.0" xmlns:dc="http://purl.org/dc/elements/1.1/"><office:meta><dc:creator>Carol White</dc:creator></office:meta></office:document-meta>`
		w.Write(cliZipOne(t, "meta.xml", meta))
	})
	return httptest.NewServer(mux)
}

func TestCrawlModeJSONFindingsDecodeWithAuthors(t *testing.T) {
	srv := cliCrawlServer(t)
	defer srv.Close()
	var stdout, stderr strings.Builder
	args := []string{"crawl", srv.URL + "/index.html", "--depth", "1", "--json", "-t", "5s", "-nc"}
	if code := Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	var findings []docmeta.Finding
	if err := json.Unmarshal([]byte(stdout.String()), &findings); err != nil {
		t.Fatalf("decode crawl json: %v", err)
	}
	authors := map[string]bool{}
	for _, f := range findings {
		authors[f.Meta.Author] = true
	}
	for _, want := range []string{"John Doe", "Dana Fox", "Carol White"} {
		if !authors[want] {
			t.Fatalf("authors %v missing %q from findings %v", authors, want, findings)
		}
	}
}

func TestCrawlModeDepthFlagLimitsRecursion(t *testing.T) {
	srv := cliCrawlServer(t)
	defer srv.Close()
	var stdout, stderr strings.Builder
	args := []string{"crawl", srv.URL + "/index.html", "--depth", "0", "-t", "5s", "-q"}
	if code := Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "doc3.odt") {
		t.Fatalf("depth 0 crawled linked page doc:\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "doc1.pdf") || !strings.Contains(stdout.String(), "doc2.docx") {
		t.Fatalf("depth 0 missing first page docs:\n%s", stdout.String())
	}
	var stdout2, stderr2 strings.Builder
	args2 := []string{"crawl", srv.URL + "/index.html", "--depth", "1", "-t", "5s", "-q"}
	if code := Run(args2, &stdout2, &stderr2); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr2.String())
	}
	for _, doc := range []string{"doc1.pdf", "doc2.docx", "doc3.odt"} {
		if !strings.Contains(stdout2.String(), doc) {
			t.Fatalf("depth 1 missing %s:\n%s", doc, stdout2.String())
		}
	}
}

func TestCrawlModeWritesFindingsFileToOutputFlag(t *testing.T) {
	srv := cliCrawlServer(t)
	defer srv.Close()
	target := filepath.Join(t.TempDir(), "findings.json")
	var stdout, stderr strings.Builder
	args := []string{"crawl", srv.URL + "/index.html", "--depth", "0", "-t", "5s", "-q", "-o", target}
	if code := Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read findings file: %v", err)
	}
	var findings []docmeta.Finding
	if err := json.Unmarshal(raw, &findings); err != nil {
		t.Fatalf("decode findings file: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings file has %d entries, want 2", len(findings))
	}
}

func TestCrawlModeTypesFlagRestrictsAndValidates(t *testing.T) {
	srv := cliCrawlServer(t)
	defer srv.Close()
	var stdout, stderr strings.Builder
	args := []string{"crawl", srv.URL + "/index.html", "--depth", "0", "--types", "pdf", "-t", "5s", "-q"}
	if code := Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "doc2.docx") || !strings.Contains(stdout.String(), "doc1.pdf") {
		t.Fatalf("types filter output wrong:\n%s", stdout.String())
	}
	var stdout2, stderr2 strings.Builder
	if code := Run([]string{"crawl", srv.URL + "/index.html", "--types", "exe"}, &stdout2, &stderr2); code != 2 {
		t.Fatalf("exit code = %d, want 2 for unknown type", code)
	}
	if !strings.Contains(stderr2.String(), "unsupported document type") {
		t.Fatalf("stderr = %q, want unsupported type", stderr2.String())
	}
}

func TestCrawlModeSizeCapFlagSkipsOversizedDocuments(t *testing.T) {
	srv := cliCrawlServer(t)
	defer srv.Close()
	var stdout, stderr strings.Builder
	args := []string{"crawl", srv.URL + "/index.html", "--depth", "0", "--max-size", "16", "-t", "5s"}
	if code := Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "author:") {
		t.Fatalf("oversized documents leaked into findings:\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "exceeds size cap") {
		t.Fatalf("stderr = %q, want size cap notes", stderr.String())
	}
}

func TestCrawlModeRejectsMissingSeedAndBadScheme(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := Run([]string{"crawl"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2 for missing seed", code)
	}
	var stdout2, stderr2 strings.Builder
	if code := Run([]string{"crawl", "ftp://example/pub"}, &stdout2, &stderr2); code != 1 {
		t.Fatalf("exit code = %d, want 1 for bad scheme", code)
	}
	if !strings.Contains(stderr2.String(), "http or https") {
		t.Fatalf("stderr = %q, want scheme error", stderr2.String())
	}
}

func summaryFixtureFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "findings.json")
	body := `[
 {"url":"http://h/1.pdf","type":"pdf","bytes":10,"meta":{"author":"John Doe","producer":"P1"}},
 {"url":"http://h/2.pdf","type":"pdf","bytes":10,"meta":{"author":"John Doe","producer":"P2"}},
 {"url":"http://h/3.odt","type":"odt","bytes":10,"meta":{"author":"Carol White"}}
]`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write summary fixture: %v", err)
	}
	return path
}

func TestSummaryModeAggregatesAuthorsAndProducers(t *testing.T) {
	path := summaryFixtureFile(t)
	var stdout, stderr strings.Builder
	if code := Run([]string{"summary", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "authors:\n  2  John Doe") || !strings.Contains(out, "  1  Carol White") {
		t.Fatalf("summary text wrong:\n%s", out)
	}
	if !strings.Contains(out, "producers:\n  1  P1\n  1  P2") {
		t.Fatalf("summary producers wrong:\n%s", out)
	}
}

func TestSummaryModeJSONEmitsCounts(t *testing.T) {
	path := summaryFixtureFile(t)
	var stdout, stderr strings.Builder
	if code := Run([]string{"summary", path, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	var got struct {
		Authors   map[string]int `json:"authors"`
		Producers map[string]int `json:"producers"`
	}
	if err := json.Unmarshal([]byte(stdout.String()), &got); err != nil {
		t.Fatalf("decode summary json: %v", err)
	}
	if got.Authors["John Doe"] != 2 || got.Producers["P2"] != 1 {
		t.Fatalf("summary json = %+v, want tallies", got)
	}
}

func TestSummaryModeRejectsJunkInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "junk.json")
	os.WriteFile(path, []byte("{not findings}"), 0o644)
	var stdout, stderr strings.Builder
	if code := Run([]string{"summary", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1 for junk input", code)
	}
	if !strings.Contains(stderr.String(), "not a findings JSON document") {
		t.Fatalf("stderr = %q, want findings error", stderr.String())
	}
}
