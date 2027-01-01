package cifailures

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestAnalyzeLaneStabilityValidatesInputs(t *testing.T) {
	if _, err := AnalyzeLaneStability(0, 1); err == nil || !strings.Contains(err.Error(), "days must be") {
		t.Errorf("days=0: got %v, want error containing %q", err, "days must be")
	}
	if _, err := AnalyzeLaneStability(1, 0); err == nil || !strings.Contains(err.Error(), "concurrency must be") {
		t.Errorf("concurrency=0: got %v, want error containing %q", err, "concurrency must be")
	}
}

func TestAnalyzeLaneStability(t *testing.T) {
	now := time.Now().UTC()
	inWindow := func(hours int64) int64 {
		return now.Add(-time.Duration(hours) * time.Hour).UnixMilli()
	}

	// rich-lane: one out-of-window build, then FAIL, FLAKY, PASS_WITH_SKIPS,
	// PASS, RUNNING (excluded), TIMED_OUT inside the window. The regular test
	// row must be ignored: only the .Overall row determines the rate.
	richTable := testGridTableResponse{
		Timestamps: []int64{
			inWindow(200), inWindow(10), inWindow(9), inWindow(8),
			inWindow(7), inWindow(6), inWindow(5),
		},
		Tests: []testGridTest{
			{
				Name: "rich-lane.Overall",
				Statuses: []testGridStatus{
					{Count: 1, Value: tgStatusPass},
					{Count: 1, Value: tgStatusFail},
					{Count: 1, Value: tgStatusFlaky},
					{Count: 1, Value: tgStatusPassWithSkips},
					{Count: 1, Value: tgStatusPass},
					{Count: 1, Value: 4}, // RUNNING: excluded from the denominator
					{Count: 1, Value: tgStatusTimedOut},
				},
			},
			{
				Name:     "rich-lane.[sig-compute] some test",
				Statuses: []testGridStatus{{Count: 7, Value: tgStatusFail}},
			},
		},
	}
	greenTable := testGridTableResponse{
		Timestamps: []int64{inWindow(4), inWindow(3)},
		Tests: []testGridTest{
			{
				Name:     "green-lane.Overall",
				Statuses: []testGridStatus{{Count: 2, Value: tgStatusPass}},
			},
		},
	}
	emptyTable := testGridTableResponse{}
	noOverallTable := testGridTableResponse{
		Timestamps: []int64{inWindow(2)},
		Tests: []testGridTest{
			{
				Name:     "no-overall-lane.[sig-compute] only tests",
				Statuses: []testGridStatus{{Count: 1, Value: tgStatusPass}},
			},
		},
	}
	runningOnlyTable := testGridTableResponse{
		Timestamps: []int64{inWindow(2)},
		Tests: []testGridTest{
			{
				Name:     "running-only-lane.Overall",
				Statuses: []testGridStatus{{Count: 1, Value: 4}}, // RUNNING
			},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/kubevirt-periodics/summary":
			json.NewEncoder(w).Encode(map[string]testgridSummaryEntry{ //nolint:errcheck
				"rich-lane":  {OverallStatus: "FAILING"},
				"empty-lane": {OverallStatus: "PASSING"},
				"error-lane": {OverallStatus: "FAILING"},
			})
		case r.URL.Path == "/kubevirt-presubmits/summary":
			json.NewEncoder(w).Encode(map[string]testgridSummaryEntry{ //nolint:errcheck
				"green-lane":        {OverallStatus: "PASSING"},
				"no-overall-lane":   {OverallStatus: "PASSING"},
				"running-only-lane": {OverallStatus: "RUNNING"},
			})
		case r.URL.Path == "/kubevirt-periodics/table" && r.URL.Query().Get("tab") == "rich-lane":
			json.NewEncoder(w).Encode(richTable) //nolint:errcheck
		case r.URL.Path == "/kubevirt-periodics/table" && r.URL.Query().Get("tab") == "empty-lane":
			json.NewEncoder(w).Encode(emptyTable) //nolint:errcheck
		case r.URL.Path == "/kubevirt-periodics/table" && r.URL.Query().Get("tab") == "error-lane":
			http.Error(w, "boom", http.StatusInternalServerError)
		case r.URL.Path == "/kubevirt-presubmits/table" && r.URL.Query().Get("tab") == "green-lane":
			json.NewEncoder(w).Encode(greenTable) //nolint:errcheck
		case r.URL.Path == "/kubevirt-presubmits/table" && r.URL.Query().Get("tab") == "no-overall-lane":
			json.NewEncoder(w).Encode(noOverallTable) //nolint:errcheck
		case r.URL.Path == "/kubevirt-presubmits/table" && r.URL.Query().Get("tab") == "running-only-lane":
			json.NewEncoder(w).Encode(runningOnlyTable) //nolint:errcheck
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	origURL := testgridBaseURL
	testgridBaseURL = server.URL
	defer func() { testgridBaseURL = origURL }()

	result, err := AnalyzeLaneStability(1, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TotalLanes != 6 {
		t.Errorf("total lanes = %d, want 6", result.TotalLanes)
	}
	generated, err := time.Parse(time.RFC3339, result.GeneratedAt)
	if err != nil {
		t.Errorf("generated_at %q is not RFC3339: %v", result.GeneratedAt, err)
	} else if time.Since(generated) > time.Minute {
		t.Errorf("generated_at %s is not recent", result.GeneratedAt)
	}
	if result.LanesWithData != 2 {
		t.Errorf("lanes with data = %d, want 2", result.LanesWithData)
	}
	if len(result.Lanes) != 2 {
		t.Fatalf("got %d lanes, want 2", len(result.Lanes))
	}

	// Sorted by failure rate descending: rich-lane (60%) before green-lane (0%).
	rich := result.Lanes[0]
	if rich.Name != "rich-lane" {
		t.Fatalf("first lane = %q, want %q", rich.Name, "rich-lane")
	}
	if rich.Passed != 2 || rich.Failed != 3 || rich.Excluded != 1 {
		t.Errorf("rich-lane passed/failed/excluded = %d/%d/%d, want 2/3/1", rich.Passed, rich.Failed, rich.Excluded)
	}
	if rich.Builds != 5 {
		t.Errorf("rich-lane builds = %d, want 5", rich.Builds)
	}
	if rich.FailureRate != 60.0 {
		t.Errorf("rich-lane failure rate = %f, want 60.0", rich.FailureRate)
	}
	wantStart := time.UnixMilli(inWindow(10)).UTC().Format(time.DateOnly)
	wantEnd := time.UnixMilli(inWindow(5)).UTC().Format(time.DateOnly)
	if rich.WindowStart != wantStart || rich.WindowEnd != wantEnd {
		t.Errorf("rich-lane window = %s..%s, want %s..%s", rich.WindowStart, rich.WindowEnd, wantStart, wantEnd)
	}
	if rich.Dashboard != "kubevirt-periodics" {
		t.Errorf("rich-lane dashboard = %q, want %q", rich.Dashboard, "kubevirt-periodics")
	}
	if !strings.HasSuffix(rich.TestGridURL, "kubevirt-periodics#rich-lane") {
		t.Errorf("rich-lane testgrid url = %q, want suffix %q", rich.TestGridURL, "kubevirt-periodics#rich-lane")
	}

	green := result.Lanes[1]
	if green.Name != "green-lane" {
		t.Fatalf("second lane = %q, want %q", green.Name, "green-lane")
	}
	if green.FailureRate != 0.0 || green.Builds != 2 {
		t.Errorf("green-lane rate/builds = %f/%d, want 0.0/2", green.FailureRate, green.Builds)
	}

	// No-data lanes sorted by name, with the reason that explains each.
	if len(result.NoDataLanes) != 4 {
		t.Fatalf("got %d no-data lanes, want 4", len(result.NoDataLanes))
	}
	wantReasons := map[string]string{
		"empty-lane":        "empty testgrid table",
		"error-lane":        "status 500",
		"no-overall-lane":   "missing .Overall row",
		"running-only-lane": "no completed builds in the last 1 days",
	}
	for i, noData := range result.NoDataLanes {
		wantName := []string{"empty-lane", "error-lane", "no-overall-lane", "running-only-lane"}[i]
		if noData.Name != wantName {
			t.Errorf("no-data lane %d = %q, want %q", i, noData.Name, wantName)
			continue
		}
		if !strings.Contains(noData.Reason, wantReasons[wantName]) {
			t.Errorf("%s reason = %q, want it to contain %q", wantName, noData.Reason, wantReasons[wantName])
		}
	}
}

func TestWriteLaneStabilityResultYAML(t *testing.T) {
	result := &LaneStabilityResult{
		ReportDate:   "2026-12-31",
		GeneratedAt:  "2026-12-31T14:05:00Z",
		AnalysisDays: 14,
		TotalLanes:   2,
		Lanes: []LaneStabilityLane{
			{
				Name: "periodic-kubevirt-e2e-k8s-1.37-s390x", Dashboard: "kubevirt-periodics",
				TestGridURL: "https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-s390x",
				Passed:      0, Failed: 55, Excluded: 0, Builds: 55, FailureRate: 100,
				WindowStart: "2026-12-17", WindowEnd: "2026-12-31",
			},
		},
		NoDataLanes: []LaneStabilityNoData{
			{
				Name: "pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance", Dashboard: "kubevirt-presubmits",
				TestGridURL: "https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance",
				Reason:      "empty testgrid table",
			},
		},
	}
	result.LanesWithData = len(result.Lanes)

	path := filepath.Join(t.TempDir(), "lane-stability.yaml")
	if err := WriteLaneStabilityResultYAML(path, result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var decoded LaneStabilityResult
	if err := yaml.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("failed to decode written YAML: %v", err)
	}
	if decoded.ReportDate != "2026-12-31" || decoded.TotalLanes != 2 || decoded.LanesWithData != 1 {
		t.Errorf("decoded header = %+v, want date 2026-12-31, 2 total, 1 with data", decoded)
	}
	if decoded.GeneratedAt != "2026-12-31T14:05:00Z" {
		t.Errorf("decoded generated_at = %q, want %q", decoded.GeneratedAt, "2026-12-31T14:05:00Z")
	}
	if len(decoded.Lanes) != 1 || decoded.Lanes[0].FailureRate != 100 || decoded.Lanes[0].Builds != 55 {
		t.Errorf("decoded lanes = %+v, want one lane with rate 100 and 55 builds", decoded.Lanes)
	}
	if len(decoded.NoDataLanes) != 1 || decoded.NoDataLanes[0].Reason != "empty testgrid table" {
		t.Errorf("decoded no-data lanes = %+v, want one entry with the empty-table reason", decoded.NoDataLanes)
	}
}
