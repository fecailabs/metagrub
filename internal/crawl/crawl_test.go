package crawl

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fecailabs/metagrub/internal/docmeta"
)

func miniPDF(author string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n1 0 obj\n<< /Author (")
	b.WriteString(author)
	b.WriteString(") /Producer (CrawlProducer) >>\nendobj\n%%EOF\n")
	return b.Bytes()
}

func zipOne(t *testing.T, name, body string) []byte {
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

func docxFixture(t *testing.T, author string) []byte {
	t.Helper()
	core := fmt.Sprintf(`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:creator>%s</dc:creator></cp:coreProperties>`, author)
	return zipOne(t, "docProps/core.xml", core)
}

func odtFixture(t *testing.T, author string) []byte {
	t.Helper()
	meta := fmt.Sprintf(`<office:document-meta xmlns:office="urn:oasis:names:tc:opendocument:xmlns:meta:1.0" xmlns:dc="http://purl.org/dc/elements/1.1/"><office:meta><dc:creator>%s</dc:creator></office:meta></office:document-meta>`, author)
	return zipOne(t, "meta.xml", meta)
}

type logCapture struct {
	mu  sync.Mutex
	vec []string
}

func (l *logCapture) add(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.vec = append(l.vec, fmt.Sprintf(format, args...))
}

func (l *logCapture) all() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.vec, "\n")
}

func crawlServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/page.html", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<html><body>\n"+
			"<a href=\"files/a.pdf\">a</a>\n"+
			"<a href=\"/files/b.docx\">b</a>\n"+
			"<a href=\"more.html\">more</a>\n"+
			"<a href=\"files/broken.pdf\">broken</a>\n"+
			"<a href=\"mailto:root@host\">mail</a>\n"+
			"</body></html>")
	})
	mux.HandleFunc("/more.html", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<html><body><a href=\"/files/c.odt\">c</a><a href=\"page.html\">back</a></body></html>")
	})
	mux.HandleFunc("/files/a.pdf", func(w http.ResponseWriter, r *http.Request) {
		w.Write(miniPDF("John Doe"))
	})
	mux.HandleFunc("/files/b.docx", func(w http.ResponseWriter, r *http.Request) {
		w.Write(docxFixture(t, "Alice Smith"))
	})
	mux.HandleFunc("/files/c.odt", func(w http.ResponseWriter, r *http.Request) {
		w.Write(odtFixture(t, "Carol White"))
	})
	mux.HandleFunc("/files/broken.pdf", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	return httptest.NewServer(mux)
}

func runCrawl(t *testing.T, seed string, mutate func(*Options)) ([]docmeta.Finding, string) {
	t.Helper()
	logs := &logCapture{}
	opts := Options{
		Seed:        seed,
		Depth:       1,
		Types:       docmeta.SupportedTypes(),
		Concurrency: 4,
		Timeout:     5 * time.Second,
		MaxSize:     1 << 20,
		Log:         logs.add,
	}
	if mutate != nil {
		mutate(&opts)
	}
	findings, err := Run(opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	sort.Slice(findings, func(i, j int) bool { return findings[i].URL < findings[j].URL })
	return findings, logs.all()
}

func authorByURL(t *testing.T, findings []docmeta.Finding) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, f := range findings {
		out[f.URL] = f.Meta.Author
	}
	return out
}

func TestCrawlDepthOneCollectsDocsFromLinkedPagesAndParsesAuthors(t *testing.T) {
	srv := crawlServer(t)
	defer srv.Close()
	findings, _ := runCrawl(t, srv.URL+"/page.html", nil)
	got := authorByURL(t, findings)
	want := map[string]string{
		srv.URL + "/files/a.pdf":  "John Doe",
		srv.URL + "/files/b.docx": "Alice Smith",
		srv.URL + "/files/c.odt":  "Carol White",
	}
	if len(got) != len(want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
	for url, author := range want {
		if got[url] != author {
			t.Fatalf("finding %s author = %q, want %q", url, got[url], author)
		}
	}
}

func TestCrawlDepthZeroCollectsOnlyFirstPageDocuments(t *testing.T) {
	srv := crawlServer(t)
	defer srv.Close()
	findings, _ := runCrawl(t, srv.URL+"/page.html", func(o *Options) { o.Depth = 0 })
	var urls []string
	for _, f := range findings {
		urls = append(urls, f.URL)
	}
	sort.Strings(urls)
	want := []string{srv.URL + "/files/a.pdf", srv.URL + "/files/b.docx"}
	if len(urls) != len(want) {
		t.Fatalf("depth 0 urls = %v, want %v", urls, want)
	}
	for i := range want {
		if urls[i] != want[i] {
			t.Fatalf("depth 0 urls = %v, want %v", urls, want)
		}
	}
}

func TestCrawlSkipsBrokenDownloadLinksGracefully(t *testing.T) {
	srv := crawlServer(t)
	defer srv.Close()
	findings, logs := runCrawl(t, srv.URL+"/page.html", nil)
	for _, f := range findings {
		if strings.Contains(f.URL, "broken.pdf") {
			t.Fatalf("broken link %s reported as finding", f.URL)
		}
	}
	if !strings.Contains(logs, "skip") || !strings.Contains(logs, "404") {
		t.Fatalf("logs = %q, want skip note for 404", logs)
	}
	if len(findings) != 3 {
		t.Fatalf("findings = %d, want 3 healthy documents", len(findings))
	}
}

func TestCrawlSkipsDocumentsOverSizeCap(t *testing.T) {
	srv := crawlServer(t)
	defer srv.Close()
	findings, logs := runCrawl(t, srv.URL+"/page.html", func(o *Options) { o.MaxSize = 16 })
	if len(findings) != 0 {
		t.Fatalf("findings = %d, want none over the size cap", len(findings))
	}
	if !strings.Contains(logs, "exceeds size cap") {
		t.Fatalf("logs = %q, want size cap skip notes", logs)
	}
}

func TestCrawlTypesFilterRestrictsCollectedExtensions(t *testing.T) {
	srv := crawlServer(t)
	defer srv.Close()
	findings, _ := runCrawl(t, srv.URL+"/page.html", func(o *Options) { o.Types = []string{"pdf"} })
	if len(findings) != 1 {
		t.Fatalf("findings = %d, want only the pdf", len(findings))
	}
	if findings[0].URL != srv.URL+"/files/a.pdf" || findings[0].Meta.Author != "John Doe" {
		t.Fatalf("finding = %+v, want a.pdf by John Doe", findings[0])
	}
}

func TestCrawlExtractsEmailsFromCrawledPdf(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/page.html" {
			fmt.Fprint(w, `<a href="mail.pdf">m</a>`)
			return
		}
		var b bytes.Buffer
		b.WriteString("%PDF-1.4\n1 0 obj\n<< /Length 52 >>\nstream\n(Mail me: scout@corp.example now) Tj\nendstream\nendobj\n%%EOF\n")
		w.Write(b.Bytes())
	}))
	defer srv.Close()
	findings, _ := runCrawl(t, srv.URL+"/page.html", nil)
	if len(findings) != 1 {
		t.Fatalf("findings = %d, want 1", len(findings))
	}
	emails := findings[0].Meta.Emails
	if len(emails) != 1 || emails[0] != "scout@corp.example" {
		t.Fatalf("emails = %v, want scout@corp.example", emails)
	}
}

func TestCrawlRejectsNonHTTPSeed(t *testing.T) {
	_, err := Run(Options{Seed: "ftp://example/pub"})
	if err == nil || !strings.Contains(err.Error(), "http or https") {
		t.Fatalf("Run ftp seed err = %v, want scheme error", err)
	}
	if _, err := Run(Options{Seed: "http://[::bad"}); err == nil {
		t.Fatal("Run malformed seed = nil error, want parse error")
	}
}
