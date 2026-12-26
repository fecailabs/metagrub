# metagrub

Document metadata harvester crawling target pages for exposed files and extracting
author traces for authorised OSINT (Go).

metagrub fetches a target page, collects links to exposed documents, downloads them,
and extracts the authorship metadata people unknowingly leave inside: PDF Info dicts
and XMP packets, OOXML `docProps/core.xml`, ODF `meta.xml`, and legacy OLE property
streams. It also pulls email addresses out of PDF text where the text is readable.

## Scope

metagrub is for authorised security testing and research. Only use it against
systems you own or are explicitly permitted to assess.

## Install

```bash
go install github.com/fecailabs/metagrub@latest
```

Or build from a checkout:

```bash
go build -o metagrub .
```

## Modes

### crawl

```bash
metagrub crawl "http://host/page" --depth 1 --types pdf,doc,docx -c 8
```

Fetches the seed page, resolves every `<a href>` to an absolute URL, and queues
linked documents whose extension matches `--types`. Same-host pages that look like
HTML are recursed into up to `--depth` levels. Each document is downloaded under the
size cap, parsed by type, and reported as one finding:

```
url:          http://host/files/quarterly.pdf
type:         pdf
bytes:        184320
author:       John Doe
producer:     TestProducer
created:      D:20240115103000Z
xmp-creator:  Jane Roe
emails:       jane.roe@example.com
```

Pages are fetched breadth-first and serially; document downloads run on a worker
pool of `-c` goroutines. Skipped downloads and unparsable files are logged to
stderr and never abort the run.

### read

```bash
metagrub read report.pdf
```

Extracts metadata from one local file using the same extractors. The document type
is detected from magic bytes (`%PDF-`, the OLE compound file header, ZIP central
directory structure) with the file extension as fallback.

### summary

```bash
metagrub crawl "http://host/page" -o findings.json -q
metagrub summary findings.json
metagrub summary findings.json --json
```

Aggregates author and producer counts across a findings JSON document produced by
`-o` (a bare JSON array or a `{"findings": [...]}` object are both accepted, `-`
reads stdin). Text output ranks entries by count; `--json` emits
`{"authors": {...}, "producers": {...}}`.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--depth n` | `1` | crawl recursion depth for same-host pages, `0` disables recursion |
| `--types list` | `pdf,doc,docx,xls,xlsx,ppt,pptx,odt` | comma separated document extensions to collect |
| `-c n` | `8` | concurrent document downloads |
| `-t duration` | `30s` | per request timeout, applied to dial, TLS, and the whole request |
| `--max-size n` | `20971520` | maximum document size in bytes, checked against `Content-Length` and the actual body |
| `--json` | off | print findings as a JSON array instead of text |
| `-o path` | off | additionally write a findings JSON document to path (the interchange format `summary` reads) |
| `-q` | off | suppress progress output on stderr |
| `-nc` | off | disable colored output (colors are also disabled automatically when stdout is not a terminal) |
| `-version` | off | print version and exit |

Flags may appear before or after the positional argument. Exit codes: `0` success,
`1` runtime failure, `2` usage error.

## How extraction works

- **PDF**: regex scan over a latin-printable window of the raw bytes for `/Author`,
  `/Producer`, `/Creator`, `/Title`, `/CreationDate` in the Info dict, handling
  escaped parentheses and hex strings; XMP is scanned for `dc:creator`,
  `dc:title`, `pdf:Producer`, and `xmp:CreatorTool`. Info dict values win; XMP fills
  gaps and is kept in `xmp-creator`. Content streams are extracted and inflated with
  zlib when needed, PDF string literals are unescaped, and an email regex runs over
  the result.
- **OOXML** (docx, xlsx, pptx): standard `archive/zip` read of `docProps/core.xml`,
  parsing `dc:creator`, `cp:lastModifiedBy`, `dcterms:created`, `dc:title`.
- **ODF** (odt): `meta.xml` is parsed for `dc:creator`, `meta:generator`,
  `meta:creation-date`, `dc:title`.
- **OLE** (doc, xls, ppt): best-effort heuristic. The tool scans for the bytes of the
  SummaryInformation format GUID
  (`F29F85E0-4FF9-1068-AB91-08002B27B3D9`) and then reads UTF-16LE property label
  strings (`Author`, `Last Author`, `Creator`, `Producer`, `Title`) adjacent to the
  GUID, decoding the neighbouring UTF-16LE run as the value. Real property streams
  store IDs and offsets rather than labels, so this recovers values only when tools
  or templates embedded labelled strings; treat OLE results as hints, not ground
  truth.

All parsing is deliberately dependency-free and best-effort: malformed files never
crash the run, they simply produce sparser findings.

## JSON schema

`--json` and `-o` emit an array of findings:

```json
[
  {
    "url": "http://host/files/quarterly.pdf",
    "type": "pdf",
    "bytes": 184320,
    "meta": {
      "type": "pdf",
      "author": "John Doe",
      "producer": "TestProducer",
      "created": "D:20240115103000Z",
      "xmpCreator": "Jane Roe",
      "emails": ["jane.roe@example.com"]
    }
  }
]
```

## Supported document types

| Extension | Family | Fields recovered |
| --- | --- | --- |
| `pdf` | PDF | author, producer, creator, title, created, xmp-creator, emails |
| `docx`, `xlsx`, `pptx` | OOXML | author, modified-by, created, title |
| `odt` | ODF | author, generator, created, title |
| `doc`, `xls`, `ppt` | OLE | author, modified-by, creator, producer, title (heuristic) |

## Development

```bash
go test ./...
go vet ./...
gofmt -l .
```

`gofmt -l .` must print nothing. Tests are fully offline: fixtures are built inside
the tests and the crawler is exercised against `httptest` servers.

## License

MIT, see [LICENSE](LICENSE).
