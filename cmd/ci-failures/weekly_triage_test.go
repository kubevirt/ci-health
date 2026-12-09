package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWeeklyTriageCommandWritesOfflineEmptyReview(t *testing.T) {
	cache := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cache, "flakefinder"), 0755); err != nil {
		t.Fatal(err)
	}
	source := `{"startOfReport":"2026-12-08T00:00:00Z","endOfReport":"2026-12-08T23:59:59Z","tests":[],"data":{}}`
	if err := os.WriteFile(filepath.Join(cache, "flakefinder", "flakefinder-2026-12-08-024h.json"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	cmd := newWeeklyTriageCommand()
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetArgs([]string{"--offline", "--days=1", "--end-date=2026-12-08", "--cache-dir", cache, "--output-dir", output})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(output, "review.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "No lanes qualified") || !strings.Contains(string(raw), "No issues/comments were posted") {
		t.Fatalf("empty review is missing scope/outcome: %s", raw)
	}
}

func TestWeeklyTriageCommandRejectsPublishingAndInvalidInputs(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"publishing", []string{"--dry-run=false"}, "read-only"},
		{"invalid date", []string{"--end-date=not-a-date"}, "invalid end-date"},
		{"invalid days", []string{"--days=0"}, "days must be"},
		{"unbounded concurrency", []string{"--concurrency=0"}, "concurrency must be"},
		{"offline K8s", []string{"--offline", "--with-k8s"}, "cannot be combined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := newWeeklyTriageCommand()
			cmd.SetOut(new(bytes.Buffer))
			cmd.SetErr(new(bytes.Buffer))
			cmd.SetArgs(tc.args)
			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}
