package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	cifailures "github.com/kubevirt/ci-health/pkg/ci-failures"
)

func laneStabilityFixture() *cifailures.LaneStabilityResult {
	return &cifailures.LaneStabilityResult{
		ReportDate:    "2026-12-31",
		GeneratedAt:   "2026-12-31T14:05:00Z",
		AnalysisDays:  14,
		TotalLanes:    3,
		LanesWithData: 2,
		Lanes: []cifailures.LaneStabilityLane{
			{
				Name: "periodic-kubevirt-e2e-k8s-1.37-s390x", Dashboard: "kubevirt-periodics",
				TestGridURL: "https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-s390x",
				Passed:      0, Failed: 55, Excluded: 0, Builds: 55, FailureRate: 100,
				WindowStart: "2026-12-17", WindowEnd: "2026-12-31",
			},
			{
				Name: "pull-kubevirt-e2e-k8s-1.36-sig-compute", Dashboard: "kubevirt-presubmits",
				TestGridURL: "https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.36-sig-compute",
				Passed:      30, Failed: 20, Excluded: 1, Builds: 50, FailureRate: 40,
				WindowStart: "2026-12-17", WindowEnd: "2026-12-31",
			},
		},
		NoDataLanes: []cifailures.LaneStabilityNoData{
			{
				Name: "pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance", Dashboard: "kubevirt-presubmits",
				TestGridURL: "https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance",
				Reason:      "empty testgrid table",
			},
		},
	}
}

func renderLaneStabilityReport(t *testing.T, result *cifailures.LaneStabilityResult, threshold float64) string {
	t.Helper()
	path, err := writeLaneStabilityReport(t.TempDir(), result, threshold)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filepath.Base(path) != "lane-stability.md" {
		t.Errorf("report file name = %q, want %q", filepath.Base(path), "lane-stability.md")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return string(raw)
}

func TestLaneStabilityReportKeepsQuarantineNoteAboveTable(t *testing.T) {
	report := renderLaneStabilityReport(t, laneStabilityFixture(), 50)

	noteIdx := strings.Index(report, "KUBEVIRT_QUARANTINE=true")
	if noteIdx < 0 {
		t.Fatalf("quarantine note missing:\n%s", report)
	}
	tableIdx := strings.Index(report, "| Lane |")
	if tableIdx < 0 {
		t.Fatalf("table header missing:\n%s", report)
	}
	if noteIdx > tableIdx {
		t.Errorf("quarantine note must sit above the table:\n%s", report)
	}
	if !strings.Contains(report, "Page generated: **2026-12-31 14:05 UTC** — data window: last 14 days (2026-12-17 to 2026-12-31).") {
		t.Errorf("generated header with recency missing or wrong:\n%s", report)
	}
	if !strings.Contains(report, "Swept 3 testgrid lanes: 2 with data, 1 without.") {
		t.Errorf("summary line missing or wrong:\n%s", report)
	}
	if !strings.Contains(report, "## Lanes with a failure rate over 50%") {
		t.Errorf("threshold heading missing:\n%s", report)
	}
}

func TestLaneStabilityReportFiltersByThreshold(t *testing.T) {
	report := renderLaneStabilityReport(t, laneStabilityFixture(), 50)

	if !strings.Contains(report, "[periodic-kubevirt-e2e-k8s-1.37-s390x](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-s390x)") {
		t.Errorf("lane above threshold missing:\n%s", report)
	}
	if !strings.Contains(report, "| 100.0% | 55 | 55 | 2026-12-17 to 2026-12-31 |") {
		t.Errorf("lane row missing rate, counts or window:\n%s", report)
	}
	if strings.Contains(report, "pull-kubevirt-e2e-k8s-1.36-sig-compute") {
		t.Errorf("lane below threshold must not appear:\n%s", report)
	}

	// "over 50%": a lane exactly at the threshold stays out of the report.
	fixture := laneStabilityFixture()
	fixture.Lanes[1].FailureRate = 50
	fixture.Lanes[1].Failed, fixture.Lanes[1].Builds = 25, 50
	report = renderLaneStabilityReport(t, fixture, 50)
	if strings.Contains(report, "pull-kubevirt-e2e-k8s-1.36-sig-compute") {
		t.Errorf("lane exactly at threshold must not appear:\n%s", report)
	}
}

func TestLaneStabilityReportWithoutQualifyingLanes(t *testing.T) {
	fixture := laneStabilityFixture()
	fixture.Lanes = nil
	fixture.LanesWithData = 0
	report := renderLaneStabilityReport(t, fixture, 50)

	if !strings.Contains(report, "No lane exceeded the threshold in this window.") {
		t.Errorf("empty-table notice missing:\n%s", report)
	}
	if !strings.Contains(report, "## Lanes without data") {
		t.Errorf("no-data section missing although the fixture has a no-data lane:\n%s", report)
	}
	if !strings.Contains(report, "- [pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance) — empty testgrid table") {
		t.Errorf("no-data entry missing:\n%s", report)
	}
}

func TestLaneStabilityReportRejectsInvalidGeneratedAt(t *testing.T) {
	fixture := laneStabilityFixture()
	fixture.GeneratedAt = "not-a-timestamp"
	_, err := writeLaneStabilityReport(t.TempDir(), fixture, 50)
	if err == nil || !strings.Contains(err.Error(), "invalid generated_at") {
		t.Fatalf("got %v, want error containing %q", err, "invalid generated_at")
	}
}
