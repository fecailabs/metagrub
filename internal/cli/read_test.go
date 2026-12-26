package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fecailabs/metagrub/internal/docmeta"
)

func fixturePDFFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "report.pdf")
	body := "%PDF-1.4\n1 0 obj\n<< /Author (John Doe) /Producer (TestProducer) /CreationDate (D:20240115103000Z) >>\nendobj\n2 0 obj\n<< /Length 48 >>\nstream\n(Contact jane.roe@example.com for details) Tj\nendstream\nendobj\n%%EOF\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func TestReadModePrintsFindingFieldsForLocalPDF(t *testing.T) {
	path := fixturePDFFile(t)
	var stdout, stderr strings.Builder
	code := Run([]string{"read", path, "-nc"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"url:          " + path,
		"type:         pdf",
		"author:       John Doe",
		"producer:     TestProducer",
		"created:      D:20240115103000Z",
		"emails:       jane.roe@example.com",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("read output missing %q:\n%s", want, out)
		}
	}
}

func TestReadModeJSONOutputDecodesToFinding(t *testing.T) {
	path := fixturePDFFile(t)
	var stdout, stderr strings.Builder
	code := Run([]string{"read", path, "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	var findings []docmeta.Finding
	if err := json.Unmarshal([]byte(stdout.String()), &findings); err != nil {
		t.Fatalf("decode json output: %v", err)
	}
	if len(findings) != 1 {
		t.Fatalf("findings = %d, want 1", len(findings))
	}
	f := findings[0]
	if f.URL != path || f.Type != "pdf" || f.Meta.Author != "John Doe" || f.Meta.XMPCreator != "" {
		t.Fatalf("finding = %+v, want pdf by John Doe", f)
	}
}

func TestReadModeWritesFindingsFileWithOutputFlag(t *testing.T) {
	path := fixturePDFFile(t)
	target := filepath.Join(t.TempDir(), "out.json")
	var stdout, stderr strings.Builder
	code := Run([]string{"read", path, "-o", target, "-q"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, stderr.String())
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read findings file: %v", err)
	}
	if !strings.Contains(string(raw), `"author": "John Doe"`) {
		t.Fatalf("findings file = %q, want author field", raw)
	}
}

func TestReadModeMissingFileExitsOne(t *testing.T) {
	var stdout, stderr strings.Builder
	code := Run([]string{"read", "/nonexistent/nope.pdf"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "no such file") {
		t.Fatalf("stderr = %q, want file error", stderr.String())
	}
}

func TestReadModeUnsupportedFileTypeExitsOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	os.WriteFile(path, []byte("hello world"), 0o644)
	var stdout, stderr strings.Builder
	code := Run([]string{"read", path}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "unsupported document type") {
		t.Fatalf("stderr = %q, want unsupported type", stderr.String())
	}
}

func TestReadModeRequiresExactlyOneFile(t *testing.T) {
	var stdout, stderr strings.Builder
	code := Run([]string{"read"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "exactly one file path") {
		t.Fatalf("stderr = %q, want argument error", stderr.String())
	}
}
