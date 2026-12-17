/*
 * This file is part of the KubeVirt project
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Copyright the KubeVirt Authors.
 *
 */

package cifailures

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWeeklyTestGridCacheSeparatesWindowsAndReplaysEachSnapshot(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	first := testGridTableResponse{
		Timestamps: []int64{day.Add(24 * time.Hour).UnixMilli(), day.UnixMilli(), day.Add(-24 * time.Hour).UnixMilli()},
		ColumnIDs:  []string{"102", "101", "100"},
		Tests: []testGridTest{{
			Name: "test", Statuses: []testGridStatus{{Count: 2, Value: 12}, {Count: 1, Value: 1}},
		}},
	}
	second := testGridTableResponse{
		Timestamps: []int64{day.Add(48 * time.Hour).UnixMilli(), day.Add(24 * time.Hour).UnixMilli(), day.Add(-24 * time.Hour).UnixMilli()},
		ColumnIDs:  []string{"103", "102", "100"},
		Tests: []testGridTest{{
			Name: "test", Statuses: []testGridStatus{{Count: 2, Value: 12}, {Count: 1, Value: 1}},
		}},
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		table := first
		if requests.Add(1) > 1 {
			table = second
		}
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}

	for _, window := range []struct {
		name  string
		start time.Time
		end   time.Time
		ids   []string
	}{
		{"first", day, day.Add(48 * time.Hour), []string{"102", "101"}},
		{"overlapping", day.Add(24 * time.Hour), day.Add(72 * time.Hour), []string{"103", "102"}},
		// The same UTC bounds expressed in another timezone identify the same snapshot.
		{"first offline", day.In(time.FixedZone("UTC-2", -2*60*60)), day.Add(48 * time.Hour).In(time.FixedZone("UTC-2", -2*60*60)), []string{"102", "101"}},
		{"overlapping offline", day.Add(24 * time.Hour), day.Add(72 * time.Hour), []string{"103", "102"}},
	} {
		t.Run(window.name, func(t *testing.T) {
			cache.offline = strings.Contains(window.name, "offline")
			lane := WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"}
			inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}

			if err := collectWeeklyLane(context.Background(), &cache, &lane, window.start, window.end, &inventory); err != nil {
				t.Fatal(err)
			}
			if lane.BuildColumns != 2 || len(lane.Tests) != 1 {
				t.Fatalf("window %s: columns=%d tests=%+v; want two columns and one test", window.name, lane.BuildColumns, lane.Tests)
			}
			if !reflect.DeepEqual(lane.Tests[0].BuildIDs, window.ids) {
				t.Errorf("window %s: failed build IDs=%v, want %v", window.name, lane.Tests[0].BuildIDs, window.ids)
			}
		})
	}
	if got := requests.Load(); got != 2 {
		t.Errorf("TestGrid requests=%d, want one per window and none for offline replay", got)
	}

	cache.offline = true
	lane := WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}
	beforeRequests := requests.Load()
	err := collectWeeklyLane(context.Background(), &cache, &lane, day.Add(48*time.Hour), day.Add(96*time.Hour), &inventory)
	if err == nil || !strings.Contains(err.Error(), "offline") {
		t.Errorf("uncached offline window: got %v, want missing offline snapshot", err)
	}
	if got := requests.Load(); got != beforeRequests {
		t.Errorf("uncached offline window made a network request: before=%d after=%d", beforeRequests, got)
	}
}

func TestWeeklyTestGridCacheSeparatesDashboardsAndTabs(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	ids := map[string]string{"/first/table:one": "101", "/second/table:one": "102", "/second/table:two": "103"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := ids[r.URL.Path+":"+r.URL.Query().Get("tab")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		table := testGridTableResponse{
			Timestamps: []int64{day.UnixMilli()}, ColumnIDs: []string{id},
			Tests: []testGridTest{{Name: "test", Statuses: []testGridStatus{{Count: 1, Value: 12}}}},
		}
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}

	for _, target := range []struct{ path, id string }{
		{"/first#one", "101"}, {"/second#one", "102"}, {"/second#two", "103"},
	} {
		lane := WeeklyLane{Name: "periodic-compute", URL: server.URL + target.path}
		inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}

		if err := collectWeeklyLane(context.Background(), &cache, &lane, day, day.Add(24*time.Hour), &inventory); err != nil {
			t.Fatal(err)
		}
		if len(lane.Tests) != 1 || !reflect.DeepEqual(lane.Tests[0].BuildIDs, []string{target.id}) {
			t.Errorf("target %s used another table: tests=%+v, want build %s", target.path, lane.Tests, target.id)
		}
	}
}

func TestWeeklyOfflineTestGridRejectsLegacyLaneOnlyCache(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	cache := weeklyCache{dir: t.TempDir(), offline: true}
	table := testGridTableResponse{
		Timestamps: []int64{day.UnixMilli()}, ColumnIDs: []string{"101"},
		Tests: []testGridTest{{Name: "test", Statuses: []testGridStatus{{Count: 1, Value: 12}}}},
	}
	writeWeeklyReviewTable(t, filepath.Join(cache.dir, "testgrid", "periodic-compute.json"), table)
	lane := WeeklyLane{Name: "periodic-compute", URL: "https://testgrid.k8s.io/dashboard#periodic-compute"}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}

	err := collectWeeklyLane(context.Background(), &cache, &lane, day, day.Add(24*time.Hour), &inventory)
	if err == nil || !strings.Contains(err.Error(), "offline") {
		t.Errorf("legacy lane-only cache: got %v, want missing window-scoped offline snapshot", err)
	}
	if len(inventory.builds) != 0 || len(lane.Tests) != 0 {
		t.Errorf("unscoped legacy data was used: builds=%v tests=%+v", inventory.builds, lane.Tests)
	}
}

func TestWeeklyTestGridProvenanceRetainsFetchTimeAndUnfilteredBoundsOnReplay(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	retainedStart, retainedEnd := day.Add(-24*time.Hour), day.Add(72*time.Hour)
	table := testGridTableResponse{
		Timestamps: []int64{retainedEnd.UnixMilli(), day.UnixMilli(), retainedStart.UnixMilli()},
		ColumnIDs:  []string{"103", "102", "101"},
		Tests:      []testGridTest{{Name: "test", Statuses: []testGridStatus{{Count: 3, Value: 12}}}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}
	var fetchedAt time.Time

	for _, mode := range []string{"online", "offline"} {
		t.Run(mode, func(t *testing.T) {
			cache.offline = mode == "offline"
			lane := WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"}
			inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}
			before := time.Now().UTC()

			if err := collectWeeklyLane(context.Background(), &cache, &lane, day, day.Add(48*time.Hour), &inventory); err != nil {
				t.Fatal(err)
			}
			after := time.Now().UTC()
			raw, err := json.Marshal(lane)
			if err != nil {
				t.Fatal(err)
			}
			var output struct {
				Coverage struct {
					FetchedAt     time.Time `json:"fetched_at"`
					RetainedStart time.Time `json:"retained_start"`
					RetainedEnd   time.Time `json:"retained_end"`
				} `json:"testgrid_coverage"`
			}
			if err := json.Unmarshal(raw, &output); err != nil {
				t.Fatal(err)
			}
			if !output.Coverage.RetainedStart.Equal(retainedStart) || !output.Coverage.RetainedEnd.Equal(retainedEnd) {
				t.Errorf("retained bounds=%+v, want full table range [%s, %s]", output.Coverage, retainedStart, retainedEnd)
			}
			if lane.BuildColumns != 1 || !lane.FirstBuild.Equal(day) || !lane.LastBuild.Equal(day) {
				t.Errorf("in-window bounds were replaced by full retained bounds: %+v", lane)
			}
			if mode == "online" {
				fetchedAt = output.Coverage.FetchedAt
				if fetchedAt.Before(before) || fetchedAt.After(after) {
					t.Errorf("snapshot fetch time=%s, want within [%s, %s]", fetchedAt, before, after)
				}
			} else if !output.Coverage.FetchedAt.Equal(fetchedAt) {
				t.Errorf("offline replay changed fetch time: got %s, want %s", output.Coverage.FetchedAt, fetchedAt)
			}
		})
	}
}

func TestWeeklyTestGridReportsUnverifiedCoverageWithoutDiscardingUsableRows(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	table := testGridTableResponse{
		Timestamps: []int64{day.Add(48 * time.Hour).UnixMilli(), day.Add(24 * time.Hour).UnixMilli()},
		ColumnIDs:  []string{"103", "102"},
		Tests:      []testGridTest{{Name: "test", Statuses: []testGridStatus{{Count: 1, Value: 12}, {Count: 1, Value: 1}}}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}
	lane := WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}
	if err := inventory.add(lane.Name, "100", 0, "source failure", true); err != nil {
		t.Fatal(err)
	}

	err := collectWeeklyLane(context.Background(), &cache, &lane, day, day.Add(72*time.Hour), &inventory)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "coverage") {
		t.Errorf("nonempty table lacking the window's beginning: got %v, want an explicit coverage gap", err)
	} else if message := strings.ToLower(err.Error()); !strings.Contains(message, "cannot verify") && !strings.Contains(message, "unverified") {
		t.Errorf("coverage warning must express uncertainty rather than invent missing runs: %v", err)
	}
	if lane.BuildColumns != 2 || len(lane.Tests) != 1 || lane.Tests[0].FailureRate != 50 {
		t.Errorf("usable partial results were discarded: %+v", lane)
	}
	if !reflect.DeepEqual(sortedWeeklyKeys(inventory.builds), []string{"100", "103"}) {
		t.Errorf("source and partial-table evidence must both survive: builds=%v", sortedWeeklyKeys(inventory.builds))
	}
}

func TestWeeklyTestGridDoesNotInferMissingRunsFromSparseObservedBuilds(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	table := testGridTableResponse{
		Timestamps: []int64{day.Add(24 * time.Hour).UnixMilli(), day.Add(-24 * time.Hour).UnixMilli()},
		ColumnIDs:  []string{"102", "101"},
		Tests:      []testGridTest{{Name: "test", Statuses: []testGridStatus{{Count: 2, Value: 12}}}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}
	lane := WeeklyLane{Name: "pull-compute", URL: server.URL + "/dashboard#pull-compute"}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}

	if err := collectWeeklyLane(context.Background(), &cache, &lane, day, day.Add(72*time.Hour), &inventory); err != nil {
		t.Fatalf("retained history predates the window; sparse in-window builds do not prove a gap: %v", err)
	}
	if lane.BuildColumns != 1 || !lane.FirstBuild.Equal(day.Add(24*time.Hour)) || !lane.LastBuild.Equal(lane.FirstBuild) {
		t.Errorf("unexpected sparse in-window observations: %+v", lane)
	}
}

func TestWeeklyTestGridWireStatusesPreserveExecutedCountsAndFailureIdentities(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	table := testGridTableResponse{
		ColumnIDs: []string{"101", "102", "103", "104", "105"},
		Tests: []testGridTest{{
			Name: "test",
			// Literal TestGrid wire values, independent of the production constants.
			Statuses: []testGridStatus{{Count: 1, Value: 1}, {Count: 1, Value: 3}, {Count: 1, Value: 12}, {Count: 1, Value: 13}, {Count: 1, Value: 0}},
		}},
	}
	for i := range table.ColumnIDs {
		table.Timestamps = append(table.Timestamps, day.Add(time.Duration(i)*time.Hour).UnixMilli())
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}
	lane := WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}

	if err := collectWeeklyLane(context.Background(), &cache, &lane, day, day.Add(24*time.Hour), &inventory); err != nil {
		t.Fatal(err)
	}
	if len(lane.Tests) != 1 {
		t.Fatalf("failed tests=%+v, want the single mixed-result test", lane.Tests)
	}
	got := lane.Tests[0]
	if got.Succeeded != 2 || got.Failed != 2 || got.Skipped != 1 || got.FailureRate != 50 || !got.HighRate {
		t.Errorf("wire status counts=%+v, want success=2 failure=2 skipped=1 rate=50%% high-rate=true", got)
	}
	if !reflect.DeepEqual(got.BuildIDs, []string{"103", "104"}) ||
		!reflect.DeepEqual(sortedWeeklyKeys(inventory.builds), []string{"103", "104"}) {
		t.Errorf("failure identities: test=%v audit=%v; want only FAIL=103 and FLAKY=104", got.BuildIDs, sortedWeeklyKeys(inventory.builds))
	}
}

func TestWeeklyTriageAuditsOverallOnlyBuildsWithoutCreatingTestCandidates(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	cacheDir := t.TempDir()
	oldLogsDir := logsDir
	logsDir = t.TempDir()
	t.Cleanup(func() { logsDir = oldLogsDir })
	source := `{"startOfReport":"2026-12-01T00:00:00Z","endOfReport":"2026-12-01T23:59:59Z","tests":["source failure"],"data":{"source failure":{"periodic-compute":{"failed":1,"jobs":[{"buildNumber":100,"severity":"red","job":"periodic-compute"}]}}}}`
	writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "flakefinder", "flakefinder-2026-12-01-024h.json"), []byte(source))
	outcomes := []struct{ id, result string }{
		{"100", "FAILURE"}, // Also present in the daily source: must be audited once.
		{"201", "FAILURE"}, {"202", "FAILURE"}, {"203", "FAILURE"},
		{"204", "FAILURE"}, {"205", "FAILURE"}, {"206", "FAILURE"},
		{"301", "SUCCESS"}, {"302", "ABORTED"}, {"303", "ERROR"},
	}
	table := testGridTableResponse{
		Tests: []testGridTest{
			{Name: "periodic-compute.Overall", Statuses: []testGridStatus{{Count: len(outcomes), Value: 12}}},
			{Name: "periodic-compute.Pod", Statuses: []testGridStatus{{Count: len(outcomes), Value: 1}}},
		},
	}
	for i, build := range outcomes {
		table.Timestamps = append(table.Timestamps, day.Add(time.Duration(i)*time.Hour).UnixMilli())
		table.ColumnIDs = append(table.ColumnIDs, "\ue000"+build.id)
		writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "builds", build.id, "finished.json"),
			[]byte(fmt.Sprintf(`{"result":%q,"timestamp":%d}`, build.result, day.Add(12*time.Hour).Unix())))
		writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "builds", build.id, "started.json"), []byte(fmt.Sprintf(`{"timestamp":%d}`, day.Unix())))
		writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "builds", build.id, "build-log.txt"), []byte("FAIL! fixture\n"))
		writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "junit", build.id+".xml"), []byte(`<testsuites><testsuite><testcase name="source failure"><failure>fixture</failure></testcase></testsuite></testsuites>`))
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)

	result, err := RunWeeklyTriage(context.Background(), WeeklyTriageOptions{
		Days: 1, EndDate: day, CacheDir: cacheDir, OutputDir: t.TempDir(), Concurrency: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("fully seeded audit has evidence gaps: %v", result.Warnings)
	}
	if result.TotalFailures != 1 || result.SelectedFailures != 1 {
		t.Errorf("job-level audit changed source test counts: total=%d selected=%d", result.TotalFailures, result.SelectedFailures)
	}
	if len(result.Lanes) != 1 || !result.Lanes[0].Opaque || len(result.Lanes[0].Tests) != 0 {
		t.Errorf("job-level signals changed test rates or opacity: %+v", result.Lanes)
	}
	if len(result.Candidates) != 0 {
		t.Errorf("six job-level failures manufactured a recurring test candidate: %+v", result.Candidates)
	}
	builds := map[string]*WeeklyBuild{}
	for _, build := range result.Builds {
		builds[build.ID] = build
	}
	if len(result.Builds) != len(outcomes) {
		t.Errorf("audit size=%d, want %d distinct source/Overall builds", len(result.Builds), len(outcomes))
	}
	for _, want := range outcomes {
		t.Run(want.id, func(t *testing.T) {
			build := builds[want.id]
			if build == nil {
				t.Fatalf("Overall-only build %s was omitted from the audit", want.id)
			}
			if build.Result != want.result {
				t.Errorf("terminal result=%s, want Prow result %s", build.Result, want.result)
			}
			if (build.AnalysisPath != "") != (want.result == "FAILURE") {
				t.Errorf("analysis path=%q for terminal result %s; only completed failures need log analysis", build.AnalysisPath, want.result)
			}
			if want.id != "100" && len(build.SourceTests) != 0 {
				t.Errorf("Overall-only build acquired fabricated source tests: %v", build.SourceTests)
			}
		})
	}
}

func TestWeeklyTestGridOverallStatusesRegisterOnlyFailureAuditIDs(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	table := testGridTableResponse{
		ColumnIDs: []string{"101", "102", "103", "104", "105"},
		Tests: []testGridTest{{
			Name:     "periodic-compute.Overall",
			Statuses: []testGridStatus{{Count: 1, Value: 12}, {Count: 1, Value: 13}, {Count: 1, Value: 1}, {Count: 1, Value: 3}, {Count: 1, Value: 0}},
		}},
	}
	for i := range table.ColumnIDs {
		table.Timestamps = append(table.Timestamps, day.Add(time.Duration(i)*time.Hour).UnixMilli())
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := json.NewEncoder(w).Encode(table); err != nil {
			t.Errorf("serve TestGrid: %v", err)
		}
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}
	lane := WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}

	if err := collectWeeklyLane(context.Background(), &cache, &lane, day, day.Add(24*time.Hour), &inventory); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sortedWeeklyKeys(inventory.builds), []string{"101", "102"}) {
		t.Errorf("Overall audit IDs=%v, want only FAIL=101 and FLAKY=102", sortedWeeklyKeys(inventory.builds))
	}
	if len(inventory.tests) != 0 || len(lane.Tests) != 0 || !lane.Opaque {
		t.Errorf("Overall observations must not become test evidence: index=%v lane=%+v", inventory.tests, lane)
	}
}

func setWeeklyReviewTestGridURL(t *testing.T, baseURL string) {
	t.Helper()
	oldURL := testgridBaseURL
	testgridBaseURL = baseURL
	t.Cleanup(func() { testgridBaseURL = oldURL })
}

func writeWeeklyReviewTable(t *testing.T, path string, table testGridTableResponse) {
	t.Helper()
	raw, err := json.Marshal(table)
	if err != nil {
		t.Fatal(err)
	}
	writeWeeklyFixtureFile(t, path, raw)
}
