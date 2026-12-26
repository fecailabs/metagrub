package crawl

import (
	"testing"
)

func TestExtractLinksResolvesRelativeHrefsToAbsoluteURLs(t *testing.T) {
	page := `<!doctype html><html><body>
<a href="files/a.pdf">a</a>
<a href="/files/b.pdf">b</a>
<a href="http://other.example/x.pdf">x</a>
<a href="../up/c.pdf">c</a>
<a href="mailto:root@host">mail</a>
<a href="javascript:void(0)">js</a>
<a href="#anchor">anchor</a>
<a href="files/a.pdf">dup</a>
<a href="meta.php?next=1&amp;tab=2">php</a>
</body></html>`
	got := ExtractLinks("http://host/dir/page.html", []byte(page))
	want := []string{
		"http://host/dir/files/a.pdf",
		"http://host/files/b.pdf",
		"http://other.example/x.pdf",
		"http://host/up/c.pdf",
		"http://host/dir/meta.php?next=1&tab=2",
	}
	if len(got) != len(want) {
		t.Fatalf("ExtractLinks = %v, want %v", got, want)
	}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("ExtractLinks[%d] = %q, want %q", i, got[i], w)
		}
	}
}

func TestExtOfStripsQueryAndFragmentsAndHandlesNoExtension(t *testing.T) {
	cases := map[string]string{
		"http://h/a.pdf?x=1":     "pdf",
		"http://h/a/b/FILE.DOCX": "docx",
		"http://h/dir/":          "",
		"http://h/dir":           "",
		"http://h/a.odt#frag":    "odt",
	}
	for link, want := range cases {
		if got := ExtOf(link); got != want {
			t.Fatalf("ExtOf(%q) = %q, want %q", link, got, want)
		}
	}
}

func TestIsPageExtRecognizesHTMLishExtensionsOnly(t *testing.T) {
	for _, ext := range []string{"html", "htm", "xhtml", "php", "asp", "aspx", "jsp"} {
		if !IsPageExt(ext) {
			t.Fatalf("IsPageExt(%q) = false, want true", ext)
		}
	}
	for _, ext := range []string{"pdf", "doc", "png", ""} {
		if IsPageExt(ext) {
			t.Fatalf("IsPageExt(%q) = true, want false", ext)
		}
	}
}

func TestSameHostTrueOnlyForMatchingHosts(t *testing.T) {
	if !SameHost("http://a.example/x.html", "http://a.example/y.html") {
		t.Fatal("SameHost same host = false, want true")
	}
	if SameHost("http://a.example/x.html", "http://b.example/y.html") {
		t.Fatal("SameHost different host = true, want false")
	}
	if SameHost("http://a.example/x.html", "/relative/only") {
		t.Fatal("SameHost missing host = true, want false")
	}
}
