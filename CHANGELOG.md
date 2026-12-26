# Changelog

## 0.1.0

Initial release.

- crawl mode: collect document links from a target page, recurse up to `--depth`
  into same-host HTML pages, download documents concurrently under a size cap, and
  extract metadata per finding
- read mode: metadata extraction for a single local document with magic byte type
  detection
- summary mode: aggregate author and producer counts over a findings JSON document,
  with text and JSON output
- extractors: PDF Info dict plus XMP scan with email harvesting from content
  streams, OOXML core properties, ODF meta.xml, and a documented best-effort OLE
  SummaryInformation heuristic for legacy doc, xls, and ppt
- flags: `--depth`, `--types`, `-c`, `-t`, `--max-size`, `--json`, `-o`, `-q`,
  `-nc`, `-version`
- zero third-party dependencies, offline test suite with in-test fixtures
