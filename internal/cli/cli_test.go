package cli

import (
	"strings"
	"testing"
)

func TestVersionFlagPrintsMetagrubVersion(t *testing.T) {
	var stdout, stderr strings.Builder
	code := Run([]string{"-version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got := stdout.String(); got != "metagrub "+Version+"\n" {
		t.Fatalf("stdout = %q, want %q", got, "metagrub "+Version+"\n")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestNoArgsPrintsUsageWithExitTwo(t *testing.T) {
	var stdout, stderr strings.Builder
	code := Run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage: metagrub") {
		t.Fatalf("stderr = %q, want usage header", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestUnknownModeExitsTwoAndNamesTheMode(t *testing.T) {
	var stdout, stderr strings.Builder
	code := Run([]string{"explode"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), `unknown mode "explode"`) {
		t.Fatalf("stderr = %q, want unknown mode report", stderr.String())
	}
	if !strings.Contains(stderr.String(), "usage: metagrub") {
		t.Fatalf("stderr = %q, want usage after unknown mode", stderr.String())
	}
}
