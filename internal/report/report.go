package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/fecailabs/metagrub/internal/docmeta"
)

func Tally(findings []docmeta.Finding) (map[string]int, map[string]int) {
	authors := map[string]int{}
	producers := map[string]int{}
	for _, f := range findings {
		if f.Meta.Author != "" {
			authors[f.Meta.Author]++
		}
		if f.Meta.Producer != "" {
			producers[f.Meta.Producer]++
		}
	}
	return authors, producers
}

func FindingsJSON(findings []docmeta.Finding) ([]byte, error) {
	if findings == nil {
		findings = []docmeta.Finding{}
	}
	return json.MarshalIndent(findings, "", "  ")
}

func LoadFindings(data []byte) ([]docmeta.Finding, error) {
	var list []docmeta.Finding
	err := json.Unmarshal(data, &list)
	if err == nil {
		return list, nil
	}
	var wrap struct {
		Findings []docmeta.Finding `json:"findings"`
	}
	if err2 := json.Unmarshal(data, &wrap); err2 == nil && wrap.Findings != nil {
		return wrap.Findings, nil
	}
	return nil, fmt.Errorf("not a findings JSON document: %v", err)
}

func FindingsText(findings []docmeta.Finding, color bool) string {
	var b strings.Builder
	for i, f := range findings {
		if i > 0 {
			b.WriteString("\n")
		}
		writeField(&b, "url", f.URL, color)
		writeField(&b, "type", f.Type, color)
		if f.Size > 0 {
			writeField(&b, "bytes", strconv.FormatInt(f.Size, 10), color)
		}
		m := f.Meta
		writeField(&b, "author", m.Author, color)
		writeField(&b, "producer", m.Producer, color)
		writeField(&b, "creator", m.Creator, color)
		writeField(&b, "title", m.Title, color)
		writeField(&b, "created", m.Created, color)
		writeField(&b, "modified-by", m.ModifiedBy, color)
		writeField(&b, "generator", m.Generator, color)
		writeField(&b, "xmp-creator", m.XMPCreator, color)
		if len(m.Emails) > 0 {
			writeField(&b, "emails", strings.Join(m.Emails, ", "), color)
		}
	}
	return b.String()
}

func writeField(b *strings.Builder, label, value string, color bool) {
	if value == "" {
		return
	}
	head := fmt.Sprintf("%-13s", label+":")
	if color {
		head = "\x1b[1m" + head + "\x1b[0m"
	}
	fmt.Fprintf(b, "%s %s\n", head, value)
}

func SummaryText(findings []docmeta.Finding) string {
	authors, producers := Tally(findings)
	var b strings.Builder
	b.WriteString("authors:\n")
	writeTally(&b, authors)
	b.WriteString("producers:\n")
	writeTally(&b, producers)
	return b.String()
}

func SummaryJSON(findings []docmeta.Finding) ([]byte, error) {
	authors, producers := Tally(findings)
	out := struct {
		Authors   map[string]int `json:"authors"`
		Producers map[string]int `json:"producers"`
	}{Authors: authors, Producers: producers}
	return json.MarshalIndent(out, "", "  ")
}

func writeTally(b *strings.Builder, m map[string]int) {
	if len(m) == 0 {
		b.WriteString("  (none)\n")
		return
	}
	type entry struct {
		name  string
		count int
	}
	entries := make([]entry, 0, len(m))
	for name, count := range m {
		entries = append(entries, entry{name: name, count: count})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return entries[i].name < entries[j].name
	})
	for _, e := range entries {
		fmt.Fprintf(b, "  %d  %s\n", e.count, e.name)
	}
}
