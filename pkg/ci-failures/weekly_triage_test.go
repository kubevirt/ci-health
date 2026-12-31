package cifailures

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWeeklyTriageWritesCompactLaneOutlineWithoutEvidenceDocument(t *testing.T) {
	root := t.TempDir()
	result := &WeeklyTriageResult{
		Mode: "read-only", TotalFailures: 795, SelectedFailures: 249,
		WindowStart: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
		Lanes: []WeeklyLane{
			{Name: "periodic-compute", URL: "https://testgrid.k8s.io/kubevirt-periodics#periodic-compute", Failures: 206, Share: float64(206) * 100 / 795},
			{Name: "pull-operator", URL: "https://testgrid.k8s.io/kubevirt-presubmits#pull-operator", Failures: 43, Share: float64(43) * 100 / 795},
		},
		Builds: []*WeeklyBuild{{
			ID: "123", Result: "FAILURE",
			Failures: []WeeklyJUnitFailure{{Name: "test", Text: "raw-log-evidence"}},
		}},
	}
	if err := WriteWeeklyTriage(root, result); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "review.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := "overall ( ∑=795, 100.00% )\n\n" +
		"- [periodic-compute](https://testgrid.k8s.io/kubevirt-periodics#periodic-compute) ( ∑=206, 25.91% )\n" +
		"- [pull-operator](https://testgrid.k8s.io/kubevirt-presubmits#pull-operator) ( ∑=43, 5.41% )\n"
	if string(raw) != want {
		t.Errorf("compact outline:\ngot:\n%s\nwant:\n%s", raw, want)
	}
	if _, err := os.Stat(filepath.Join(root, "evidence.md")); !os.IsNotExist(err) {
		t.Errorf("separate evidence document must not be generated; stat error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "raw-log-evidence") {
		t.Error("internal JSON lost the evidence needed for approved issue bodies/comments")
	}
}

func TestWeeklyTriageOfflineReconcilesOpaqueLanesAndAbortedJUnit(t *testing.T) {
	options := weeklyFixture(t)
	result, err := RunWeeklyTriage(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalFailures != 20 || result.SelectedFailures != 18 || len(result.Lanes) != 2 {
		t.Fatalf("selection = total %d selected %d lanes %+v; want 20, 18, two lanes (exclude exact 5%% and roots)",
			result.TotalFailures, result.SelectedFailures, result.Lanes)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("unexpected gaps: %v", result.Warnings)
	}
	if len(result.Builds) != 12 {
		t.Fatalf("got %d builds, want 12 deduplicated source builds", len(result.Builds))
	}
	var highRate []string
	for _, lane := range result.Lanes {
		if lane.Name == "pull-migration" && !lane.Opaque {
			t.Error("migration lane must remain opaque despite complete source build enumeration")
		}
		for _, test := range lane.Tests {
			if test.HighRate {
				highRate = append(highRate, test.Name)
			}
		}
	}
	slices.Sort(highRate)
	if !reflect.DeepEqual(highRate, []string{"rate thirty", "sparse"}) {
		t.Errorf("high-rate tests = %v; want 30%% and 1/4 sparse test, excluding exact 20%%", highRate)
	}
	for _, candidate := range result.Candidates {
		switch candidate.Name {
		case "recurring", "other":
			if candidate.Qualifies || len(candidate.FailedIDs) != 5 || len(candidate.AbortedIDs) != 1 {
				t.Errorf("aborted build must not turn five failures into a qualifying cluster: %+v", candidate)
			}
		case "migration":
			if !candidate.Qualifies || len(candidate.FailedIDs) != 6 {
				t.Errorf("opaque source cluster was lost: %+v", candidate)
			}
		}
	}
	if len(result.Candidates) != 3 {
		t.Fatalf("got %d recurring candidates, want three", len(result.Candidates))
	}
	aborted := result.Builds[5]
	if aborted.ID != "2130623393651757056" || aborted.Result != "ABORTED" || len(aborted.Failures) != 2 || aborted.AnalysisPath != "" {
		t.Errorf("exact large ID and aborted JUnit evidence were not preserved: %+v", aborted)
	}
	if err := WriteWeeklyTriage(options.OutputDir, result); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(options.OutputDir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"build_id": "2130623393651757056"`) {
		t.Error("JSON output rounded or changed the exact build ID")
	}
	// Replaying the same fixed inputs is deterministic and needs no live service.
	replayed, err := RunWeeklyTriage(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, replayed) {
		t.Error("offline replay changed the collected evidence")
	}
}

func TestWeeklyTriageRejectsMismatchedSourceMarkdown(t *testing.T) {
	options := weeklyFixture(t)
	options.SourceReport = filepath.Join(t.TempDir(), "source.md")
	writeWeeklyFixtureFile(t, options.SourceReport, []byte("overall ( ∑=19, 100.00% )\n"))
	if _, err := RunWeeklyTriage(context.Background(), options); err == nil || !strings.Contains(err.Error(), "total") {
		t.Fatalf("got %v, want mismatched source total error", err)
	}
	result := &WeeklyTriageResult{TotalFailures: 20, Lanes: []WeeklyLane{{Name: "periodic-compute", Failures: 12}}}
	if err := checkWeeklySourceReport([]byte("overall ( ∑=20,\n[periodic-compute](https://example.invalid) ( ∑=12,"), result); err != nil {
		t.Errorf("matching source report rejected: %v", err)
	}
}

func TestWeeklyTriageKeepsMissingLaneCoverageAsAnExplicitGap(t *testing.T) {
	options := weeklyFixture(t)
	end := options.EndDate.AddDate(0, 0, 1)
	if err := os.Remove(weeklyFixtureTestGridPath(t, options.CacheDir, "periodic-compute", end.AddDate(0, 0, -1), end)); err != nil {
		t.Fatal(err)
	}
	result, err := RunWeeklyTriage(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Lanes) != 2 || result.Lanes[0].Error == "" || len(result.Warnings) == 0 || len(result.Builds) != 12 {
		t.Fatalf("missing table lost its source builds or was treated as healthy: %+v", result)
	}
}

func TestWeeklyK8sResumeRequiresMatchingBuildAndSnapshots(t *testing.T) {
	root := t.TempDir()
	build := &WeeklyBuild{ID: "123", URL: "https://example.invalid/build/123"}
	path := filepath.Join(root, "builds", "123", "k8s-analysis.yaml")
	writeWeeklyFixtureFile(t, path, []byte("prow_job_url: https://example.invalid/build/123\nbuild_id: 123\ncompleted: true\nsnapshots:\n  - process: suite\n    failure_count: 0\n"))
	if err := collectWeeklyK8s(root, build); err != nil || build.K8sPath != path {
		t.Fatalf("matching completed K8s analysis was not reused: %+v, %v", build, err)
	}
	writeWeeklyFixtureFile(t, path, []byte("prow_job_url: https://example.invalid/build/456\nbuild_id: 456\n"))
	if err := collectWeeklyK8s(root, build); err == nil {
		t.Error("a different build's cached K8s analysis was accepted")
	}
	writeWeeklyFixtureFile(t, path, []byte("prow_job_url: https://example.invalid/build/123\nbuild_id: 123\nsnapshots:\n  - process: suite\n    failure_count: 0\n"))
	if err := collectWeeklyK8s(root, build); err == nil {
		t.Error("an incomplete cached K8s analysis was reused instead of retried")
	}
}

func TestWeeklyCacheUsesReadOnlyRequestsAndOfflineNeverFetches(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet {
			t.Errorf("unexpected mutation method %s", r.Method)
		}
		_, _ = w.Write([]byte("cached input"))
	}))
	defer server.Close()
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}
	for range 2 {
		raw, err := cache.get(context.Background(), "data/input.json", server.URL)
		if err != nil || string(raw) != "cached input" {
			t.Fatalf("cache read = %q, %v", raw, err)
		}
	}
	cache.offline = true
	if _, err := cache.get(context.Background(), "missing.json", server.URL); err == nil {
		t.Error("missing offline input was not reported")
	}
	if requests.Load() != 1 {
		t.Errorf("got %d requests; cache/replay must make exactly one GET", requests.Load())
	}
	if _, err := cache.get(context.Background(), "../escape", server.URL); err == nil {
		t.Error("cache path traversal accepted")
	}
}

func TestWeeklyJUnitHandlesNestedSuitesAndErrors(t *testing.T) {
	raw := []byte(`<testsuites><testsuite><testsuite>
<testcase name="a [QUARANTINE] test"><failure message="assertion">expected failed</failure><error>cleanup</error></testcase>
<testcase name="passing"/>
</testsuite></testsuite></testsuites>`)
	failures, err := parseWeeklyJUnit(raw)
	if err != nil || len(failures) != 2 || failures[0].Normalized != "a test" || failures[1].Text != "cleanup" {
		t.Fatalf("JUnit failures = %+v, %v", failures, err)
	}
	for _, raw := range []string{"", "<html>not junit</html>", "<testsuites><testcase>"} {
		if _, err := parseWeeklyJUnit([]byte(raw)); err == nil {
			t.Errorf("invalid JUnit accepted: %q", raw)
		}
	}
}

func TestWeeklyLaneOutlineEscapesNamesAndMarksIncompleteInvestigation(t *testing.T) {
	result := &WeeklyTriageResult{
		TotalFailures: 1,
		Lanes: []WeeklyLane{{
			Name: "<script>bad</script>", URL: "https://example.invalid", Failures: 1, Share: 100,
			Error: "raw collector details",
		}},
	}
	out := renderWeeklyTriage(result)
	if strings.Contains(out, "<script>") || !strings.Contains(out, "&lt;script&gt;") ||
		!strings.Contains(out, "investigation incomplete") || strings.Contains(out, "raw collector details") {
		t.Fatalf("unsafe or excessively detailed outline:\n%s", out)
	}
}

func TestWeeklyBuildIndexRejectsWrongLaneAndPreservesLargeID(t *testing.T) {
	build := &WeeklyBuild{ID: "2130623393651757056", Lane: "pull-migration"}
	target := "gs://kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/123/pull-migration/2130623393651757056"
	if err := setWeeklyBuildURL(build, target); err != nil || build.PR != 123 || !strings.HasSuffix(build.URL, build.ID) {
		t.Fatalf("resolution = %+v, %v", build, err)
	}
	for _, invalid := range []string{
		strings.Replace(target, "pull-migration", "another-lane", 1),
		strings.Replace(target, "kubevirt-prow", "another-bucket", 1),
		target + "?redirect=elsewhere",
	} {
		if err := setWeeklyBuildURL(build, invalid); err == nil {
			t.Errorf("unsafe index target accepted: %s", invalid)
		}
	}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}
	if err := inventory.add("../bad", build.ID, 0, "test", true); err == nil {
		t.Error("unsafe source lane accepted")
	}
}

func weeklyFixture(t *testing.T) WeeklyTriageOptions {
	t.Helper()
	cacheDir := t.TempDir()
	oldLogsDir := logsDir
	logsDir = t.TempDir() // Do not accidentally reuse the developer's real caches.
	t.Cleanup(func() { logsDir = oldLogsDir })
	day := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	computeIDs := []string{"2130623393651757051", "2130623393651757052", "2130623393651757053", "2130623393651757054", "2130623393651757055", "2130623393651757056"}
	migrationIDs := []string{"2130623393651757061", "2130623393651757062", "2130623393651757063", "2130623393651757064", "2130623393651757065", "2130623393651757066"}
	report := FlakefinderReport{
		StartOfReport: day.Format(time.RFC3339),
		EndOfReport:   day.AddDate(0, 0, 1).Add(-time.Second).Format(time.RFC3339),
		Tests:         []string{"recurring", "other", "migration", "boundary", "small", "root"},
		Data: map[string]map[string]*TestDetails{
			"recurring": {"periodic-compute": {Failed: 6}},
			"other":     {"periodic-compute": {Failed: 6}},
			"migration": {"pull-migration": {Failed: 6}},
			"boundary":  {"periodic-boundary": {Failed: 1}},
			"small":     {"periodic-small": {Failed: 1}},
			"root":      {"periodic-compute-root": {Failed: 100}},
		},
	}
	for _, item := range []struct {
		lane  string
		ids   []string
		names []string
		pr    int
	}{
		{"periodic-compute", computeIDs, []string{"recurring", "other"}, 0},
		{"pull-migration", migrationIDs, []string{"migration"}, 123},
	} {
		for i, id := range item.ids {
			for _, name := range item.names {
				report.Data[name][item.lane].Jobs = append(report.Data[name][item.lane].Jobs,
					FlakefinderJob{BuildNumber: json.Number(id), Severity: "red", PR: item.pr, Job: item.lane})
			}
			status := "FAILURE"
			if item.pr == 0 && i == 5 {
				status = "ABORTED"
			}
			buildDir := filepath.Join(cacheDir, "builds", id)
			writeWeeklyFixtureFile(t, filepath.Join(buildDir, "finished.json"), []byte(fmt.Sprintf(`{"result":%q,"timestamp":%d}`, status, day.Add(time.Hour).Unix())))
			writeWeeklyFixtureFile(t, filepath.Join(buildDir, "started.json"), []byte(fmt.Sprintf(`{"timestamp":%d}`, day.Unix())))
			writeWeeklyFixtureFile(t, filepath.Join(buildDir, "build-log.txt"), []byte("FAIL! test failure\n"))
			var xml strings.Builder
			xml.WriteString("<testsuites><testsuite>")
			for _, name := range item.names {
				fmt.Fprintf(&xml, `<testcase name="%s"><failure>expected failure</failure></testcase>`, name)
			}
			xml.WriteString("</testsuite></testsuites>")
			writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "junit", id+".xml"), []byte(xml.String()))
		}
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "flakefinder", "flakefinder-2026-12-08-024h.json"), raw)
	for _, lane := range []string{"periodic-compute", "pull-migration", "periodic-boundary", "periodic-small"} {
		table := testGridTableResponse{}
		for i := range 10 {
			table.Timestamps = append(table.Timestamps, day.Add(time.Duration(i)*time.Hour).UnixMilli())
			id := fmt.Sprintf("21306233936517570%02d", 71+i)
			if i < 6 {
				id = computeIDs[i]
				if lane == "pull-migration" {
					id = migrationIDs[i]
				}
			}
			table.ColumnIDs = append(table.ColumnIDs, "\ue000"+id)
		}
		table.Tests = []testGridTest{
			{Name: lane + ".Overall", Statuses: []testGridStatus{{Count: 10, Value: tgStatusPass}}},
			{Name: lane + ".Pod", Statuses: []testGridStatus{{Count: 10, Value: tgStatusPass}}},
		}
		if lane == "periodic-compute" {
			table.Tests = append(table.Tests,
				testGridTest{Name: "rate twenty", Statuses: []testGridStatus{{Count: 2, Value: tgStatusFail}, {Count: 8, Value: tgStatusPass}}},
				testGridTest{Name: "rate thirty", Statuses: []testGridStatus{{Count: 1, Value: tgStatusPass}, {Count: 3, Value: tgStatusFail}, {Count: 6, Value: tgStatusPass}}},
				testGridTest{Name: "sparse", Statuses: []testGridStatus{{Count: 1, Value: tgStatusFail}, {Count: 3, Value: tgStatusPass}, {Count: 6, Value: 0}}},
			)
		}
		writeWeeklyReviewSnapshot(t, weeklyFixtureTestGridPath(t, cacheDir, lane, day, day.AddDate(0, 0, 1)), table)
	}
	return WeeklyTriageOptions{Days: 1, EndDate: day, CacheDir: cacheDir, OutputDir: t.TempDir(), Concurrency: 2, Offline: true}
}

func weeklyFixtureTestGridPath(t *testing.T, cacheDir, lane string, start, end time.Time) string {
	t.Helper()
	dashboard, tab, err := ParseTestGridURL(testgridURLForJob(lane))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(cacheDir, weeklyTestGridKey(dashboard, tab, start, end))
}

func writeWeeklyReviewSnapshot(t *testing.T, path string, table testGridTableResponse) {
	t.Helper()
	snapshot := weeklyTestGridSnapshot{FetchedAt: time.Date(2026, 12, 9, 1, 2, 3, 0, time.UTC), Table: table}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	writeWeeklyFixtureFile(t, path, raw)
}

func writeWeeklyFixtureFile(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
}
