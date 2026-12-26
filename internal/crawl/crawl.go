package crawl

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/fecailabs/metagrub/internal/docmeta"
)

type Options struct {
	Seed        string
	Depth       int
	Types       []string
	Concurrency int
	Timeout     time.Duration
	MaxSize     int64
	Log         func(format string, args ...any)
}

type pageJob struct {
	url   string
	depth int
}

func Run(opts Options) ([]docmeta.Finding, error) {
	if opts.Concurrency <= 0 {
		opts.Concurrency = 8
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Second
	}
	if opts.MaxSize <= 0 {
		opts.MaxSize = 20 * 1024 * 1024
	}
	if opts.Depth < 0 {
		opts.Depth = 0
	}
	base, err := url.Parse(opts.Seed)
	if err != nil {
		return nil, fmt.Errorf("invalid seed url: %v", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, fmt.Errorf("seed must be an http or https url")
	}
	if len(opts.Types) == 0 {
		opts.Types = docmeta.SupportedTypes()
	}
	typeSet := map[string]bool{}
	for _, t := range opts.Types {
		typeSet[strings.ToLower(strings.TrimPrefix(strings.ToLower(t), "."))] = true
	}
	logf := opts.Log
	if logf == nil {
		logf = func(string, ...any) {}
	}
	client := NewClient(opts.Timeout)
	seed := base.String()

	findings := []docmeta.Finding{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	jobs := make(chan string)
	seenDocs := map[string]bool{}
	queued := map[string]bool{seed: true}

	for i := 0; i < opts.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for link := range jobs {
				body, _, err := Get(client, link, opts.MaxSize)
				if err != nil {
					logf("skip %s: %v", link, err)
					continue
				}
				ext := ExtOf(link)
				meta, err := docmeta.Extract(docmeta.KindForExt(ext), body)
				if err != nil {
					logf("parse %s: %v", link, err)
				}
				f := docmeta.Finding{URL: link, Type: ext, Size: int64(len(body)), Meta: meta}
				mu.Lock()
				findings = append(findings, f)
				mu.Unlock()
				logf("found %s (%s, %d bytes)", link, ext, len(body))
			}
		}()
	}

	pages := []pageJob{{url: seed, depth: 0}}
	visited := map[string]bool{}
	for len(pages) > 0 {
		job := pages[0]
		pages = pages[1:]
		if visited[job.url] {
			continue
		}
		visited[job.url] = true
		body, finalURL, err := Get(client, job.url, opts.MaxSize)
		if err != nil {
			logf("page %s: %v", job.url, err)
			continue
		}
		logf("page %s (%d bytes, depth %d)", job.url, len(body), job.depth)
		for _, link := range ExtractLinks(finalURL, body) {
			ext := ExtOf(link)
			if typeSet[ext] {
				if !seenDocs[link] {
					seenDocs[link] = true
					jobs <- link
				}
				continue
			}
			if job.depth+1 <= opts.Depth && (ext == "" || IsPageExt(ext)) && !queued[link] && SameHost(seed, link) {
				queued[link] = true
				pages = append(pages, pageJob{url: link, depth: job.depth + 1})
			}
		}
	}
	close(jobs)
	wg.Wait()
	return findings, nil
}
