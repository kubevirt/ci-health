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
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func writeWeeklyFeedbackReport(t *testing.T, cacheDir string, day time.Time, tests []string, data map[string]map[string]*TestDetails) {
	t.Helper()
	report := FlakefinderReport{
		StartOfReport: day.Format(time.RFC3339),
		EndOfReport:   day.AddDate(0, 0, 1).Add(-time.Second).Format(time.RFC3339),
		Tests:         tests,
		Data:          data,
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "flakefinder", fmt.Sprintf("flakefinder-%s-024h.json", day.Format(time.DateOnly))), raw)
}

func writeWeeklyFeedbackPassingLaneSnapshot(t *testing.T, cacheDir, lane string, day time.Time) {
	t.Helper()
	table := testGridTableResponse{
		Timestamps: []int64{day.Add(-24 * time.Hour).UnixMilli(), day.UnixMilli(), day.Add(2 * time.Hour).UnixMilli()},
		ColumnIDs:  []string{"901", "902", "903"},
		Tests: []testGridTest{
			{Name: lane + ".Overall", Statuses: []testGridStatus{{Count: 3, Value: tgStatusPass}}},
			{Name: lane + ".Pod", Statuses: []testGridStatus{{Count: 3, Value: tgStatusPass}}},
		},
	}
	writeWeeklyReviewSnapshot(t, weeklyFixtureTestGridPath(t, cacheDir, lane, day, day.AddDate(0, 0, 1)), table)
}

// writeWeeklyFeedbackRateLaneSnapshot writes a snapshot whose in-window test
// row records the given failed and succeeded executions; the rate axis reads
// its denominator from here, never from flakefinder's failure-only listing.
func writeWeeklyFeedbackRateLaneSnapshot(t *testing.T, cacheDir, lane string, day time.Time, failed, succeeded int) {
	t.Helper()
	table := testGridTableResponse{}
	statuses := []testGridStatus{{Count: failed, Value: tgStatusFail}}
	if succeeded > 0 {
		statuses = append(statuses, testGridStatus{Count: succeeded, Value: tgStatusPass})
	}
	for i := range failed + succeeded {
		table.Timestamps = append(table.Timestamps, day.Add(time.Duration(i)*time.Hour).UnixMilli())
		table.ColumnIDs = append(table.ColumnIDs, fmt.Sprintf("9%02d", i))
	}
	table.Tests = []testGridTest{
		{Name: lane + ".Overall", Statuses: []testGridStatus{{Count: failed + succeeded, Value: tgStatusPass}}},
		{Name: lane + ".Pod", Statuses: []testGridStatus{{Count: failed + succeeded, Value: tgStatusPass}}},
		{Name: lane + " live test", Statuses: statuses},
	}
	writeWeeklyReviewSnapshot(t, weeklyFixtureTestGridPath(t, cacheDir, lane, day, day.AddDate(0, 0, 1)), table)
}

func writeWeeklyFeedbackBuild(t *testing.T, cacheDir, id, result, buildLog string, junit string, day time.Time) {
	t.Helper()
	writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "builds", id, "finished.json"),
		[]byte(fmt.Sprintf(`{"result":%q,"timestamp":%d}`, result, day.Add(12*time.Hour).Unix())))
	writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "builds", id, "started.json"), []byte(fmt.Sprintf(`{"timestamp":%d}`, day.Unix())))
	writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "builds", id, "build-log.txt"), []byte(buildLog))
	writeWeeklyFixtureFile(t, filepath.Join(cacheDir, "junit", id+".xml"), []byte(junit))
}

// weeklyFeedbackSignatureText returns error texts that differ only in digits,
// hex identifiers, and timestamps: variable tokens that normalization must
// mask so the texts cluster as one recurring signature.
func weeklyFeedbackSignatureText(index int) string {
	return fmt.Sprintf("failed to sync virt-handler: node worker-%08x exceeded deadline after %ds (attempt %d)",
		uint64(0xa1b2c3d0)+uint64(index), 480+index, 3+index)
}

func weeklyFeedbackTestcaseXML(name, text string) string {
	return fmt.Sprintf(`<testcase name=%q><failure message="sync failed">%s</failure></testcase>`, name, text)
}

func TestWeeklyTriageSelectsFailingEveryTimeLanesByLaneRate(t *testing.T) {
	day := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	cacheDir := t.TempDir()
	oldLogsDir := logsDir
	logsDir = t.TempDir()
	t.Cleanup(func() { logsDir = oldLogsDir })

	compute := "KubeVirt Tests Suite.[sig-compute] compute test"
	s390x := "KubeVirt Tests Suite.[sig-s390x] s390x test"
	boundary := "KubeVirt Tests Suite.[sig-compute] boundary test"
	quarantined := "KubeVirt Tests Suite.[sig-compute] always quarantined [QUARANTINE]"
	writeWeeklyFeedbackReport(t, cacheDir, day,
		[]string{compute, s390x, boundary, quarantined},
		map[string]map[string]*TestDetails{
			compute:     {"periodic-compute": {Failed: 120}},
			s390x:       {"periodic-s390x": {Failed: 6}},
			boundary:    {"periodic-boundary": {Failed: 5, Succeeded: 5}},
			quarantined: {"periodic-quarantined": {Failed: 6}},
		})
	writeWeeklyFeedbackPassingLaneSnapshot(t, cacheDir, "periodic-compute", day)
	writeWeeklyFeedbackRateLaneSnapshot(t, cacheDir, "periodic-s390x", day, 6, 0)
	writeWeeklyFeedbackRateLaneSnapshot(t, cacheDir, "periodic-boundary", day, 5, 5)
	// The flake-stats Markdown omits small-share lanes, so the rate-selected
	// lanes below must not be required to appear in it.
	source := "overall ( ∑=137, 100.00% )\n" +
		"[periodic-compute](https://testgrid.k8s.io/kubevirt-periodics#periodic-compute) ( ∑=120, 87.59% )\n"
	sourcePath := filepath.Join(t.TempDir(), "source.md")
	writeWeeklyFixtureFile(t, sourcePath, []byte(source))
	failingServer := httptest.NewServer(http.HandlerFunc(http.NotFound))
	defer failingServer.Close()
	setWeeklyReviewTestGridURL(t, failingServer.URL)

	output := t.TempDir()
	result, err := RunWeeklyTriage(context.Background(), WeeklyTriageOptions{
		Days: 1, EndDate: day, CacheDir: cacheDir, OutputDir: output, Concurrency: 2,
		SourceReport: sourcePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteWeeklyTriage(output, result); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(output, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		TotalFailures    int `json:"total_source_failures"`
		SelectedFailures int `json:"selected_source_failures"`
		Lanes            []struct {
			Name            string  `json:"name"`
			SelectionReason string  `json:"selection_reason"`
			LaneFailureRate float64 `json:"lane_failure_rate"`
		} `json:"lanes"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.TotalFailures != 137 {
		t.Errorf("total source failures = %d, want 137", decoded.TotalFailures)
	}
	if decoded.SelectedFailures != 131 {
		t.Errorf("selected source failures = %d, want 131 (120 share + 6 rate + 5 rate)", decoded.SelectedFailures)
	}
	wantLanes := []struct {
		Name   string
		Reason string
		Rate   float64
	}{
		{"periodic-compute", "share", 0},
		{"periodic-s390x", "rate", 100},
		{"periodic-boundary", "rate", 50},
	}
	if len(decoded.Lanes) != len(wantLanes) {
		t.Fatalf("lanes = %+v, want %d entries (source order first, then lane rate descending)", decoded.Lanes, len(wantLanes))
	}
	for i, want := range wantLanes {
		got := decoded.Lanes[i]
		if got.Name != want.Name || got.SelectionReason != want.Reason || got.LaneFailureRate != want.Rate {
			t.Errorf("lane %d = %s (%s, rate %v), want %s (%s, rate %v)", i,
				got.Name, got.SelectionReason, got.LaneFailureRate, want.Name, want.Reason, want.Rate)
		}
	}
	for _, lane := range decoded.Lanes {
		if lane.Name == "periodic-quarantined" {
			t.Error("quarantine-only failures must not select a lane")
		}
	}
	review, err := os.ReadFile(filepath.Join(output, "review.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, wantLine := range []string{
		"- [periodic-compute](https://testgrid.k8s.io/kubevirt-periodics#periodic-compute) ( ∑=120, 87.59% )",
		"- [periodic-s390x](https://testgrid.k8s.io/kubevirt-periodics#periodic-s390x) ( ∑=6, 4.38% share, 100.00% lane rate )",
		"- [periodic-boundary](https://testgrid.k8s.io/kubevirt-periodics#periodic-boundary) ( ∑=5, 3.65% share, 50.00% lane rate )",
	} {
		if !strings.Contains(string(review), wantLine) {
			t.Errorf("review outline lacks line %q:\n%s", wantLine, review)
		}
	}
}

func TestWeeklyTriageClustersRecurringSignaturesAcrossTestNames(t *testing.T) {
	day := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	cacheDir := t.TempDir()
	oldLogsDir := logsDir
	logsDir = t.TempDir()
	t.Cleanup(func() { logsDir = oldLogsDir })

	lane := "periodic-compute"
	names := []string{
		"KubeVirt Tests Suite.[sig-compute] test one",
		"KubeVirt Tests Suite.[sig-compute] test two",
		"KubeVirt Tests Suite.[sig-compute] test three",
		"KubeVirt Tests Suite.[sig-compute] test three alternate",
		"KubeVirt Tests Suite.[sig-compute] test four",
		"KubeVirt Tests Suite.[sig-compute] test five",
		"KubeVirt Tests Suite.[sig-compute] test six",
	}
	data := map[string]map[string]*TestDetails{}
	for i, name := range names {
		id := fmt.Sprintf("%d", 201+i)
		if i >= 3 {
			id = fmt.Sprintf("%d", 200+i)
		}
		data[name] = map[string]*TestDetails{lane: {
			Failed: 1,
			Jobs:   []FlakefinderJob{{BuildNumber: json.Number(id), Severity: "red", Job: lane}},
		}}
		switch i {
		case 2:
			// Build 203 reports the same signature through a second test name;
			// the build must still count once toward qualification.
			junit := "<testsuites><testsuite>" +
				weeklyFeedbackTestcaseXML(names[2], weeklyFeedbackSignatureText(2)) +
				weeklyFeedbackTestcaseXML(names[3], weeklyFeedbackSignatureText(3)) +
				"</testsuite></testsuites>"
			writeWeeklyFeedbackBuild(t, cacheDir, id, "FAILURE", "", junit, day)
		case 3:
			// Build 203 was already written above with both test cases.
		default:
			junit := "<testsuites><testsuite>" + weeklyFeedbackTestcaseXML(name, weeklyFeedbackSignatureText(i)) + "</testsuite></testsuites>"
			writeWeeklyFeedbackBuild(t, cacheDir, id, "FAILURE", "", junit, day)
		}
	}
	writeWeeklyFeedbackReport(t, cacheDir, day, names, data)
	writeWeeklyFeedbackPassingLaneSnapshot(t, cacheDir, lane, day)
	failingServer := httptest.NewServer(http.HandlerFunc(http.NotFound))
	defer failingServer.Close()
	setWeeklyReviewTestGridURL(t, failingServer.URL)

	output := t.TempDir()
	result, err := RunWeeklyTriage(context.Background(), WeeklyTriageOptions{
		Days: 1, EndDate: day, CacheDir: cacheDir, OutputDir: output, Concurrency: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteWeeklyTriage(output, result); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(output, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		SignatureCandidates []struct {
			Signature     string   `json:"signature"`
			BuildIDs      []string `json:"reported_build_ids"`
			FailedIDs     []string `json:"completed_failed_build_ids"`
			Qualifies     bool     `json:"more_than_five_completed_failures"`
			AffectedTests []struct {
				Name     string   `json:"name"`
				BuildIDs []string `json:"build_ids"`
			} `json:"affected_tests"`
		} `json:"recurring_signature_candidates"`
		Candidates []struct {
			Name string `json:"name"`
		} `json:"recurring_test_candidates"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.SignatureCandidates) != 1 {
		t.Fatalf("signature candidates = %+v, want exactly the one shared provisioning signature", decoded.SignatureCandidates)
	}
	got := decoded.SignatureCandidates[0]
	if !strings.Contains(got.Signature, "failed to sync virt-handler") {
		t.Errorf("signature representative %q lost the stable error core", got.Signature)
	}
	if !got.Qualifies || !reflect.DeepEqual(got.FailedIDs, []string{"201", "202", "203", "204", "205", "206"}) {
		t.Errorf("signature qualification = %+v, want six distinct completed failed builds counted once each", got)
	}
	if !reflect.DeepEqual(got.BuildIDs, got.FailedIDs) {
		t.Errorf("reported builds %v differ from completed failures %v", got.BuildIDs, got.FailedIDs)
	}
	var affected []string
	for _, test := range got.AffectedTests {
		affected = append(affected, test.Name)
		if len(test.BuildIDs) != 1 {
			t.Errorf("affected test %q reports builds %v, want its single build", test.Name, test.BuildIDs)
		}
	}
	slices.Sort(affected)
	want := slices.Clone(names)
	slices.Sort(want)
	if !reflect.DeepEqual(affected, want) {
		t.Errorf("affected tests = %v, want all seven names %v", affected, want)
	}
	if len(decoded.Candidates) != 0 {
		t.Errorf("name-based candidates %v were manufactured from a shared signature across distinct names", decoded.Candidates)
	}
}

func TestWeeklyTriageClustersRecurringSignaturesFromBuildLogs(t *testing.T) {
	day := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	cacheDir := t.TempDir()
	oldLogsDir := logsDir
	logsDir = t.TempDir()
	t.Cleanup(func() { logsDir = oldLogsDir })

	lane := "periodic-compute"
	data := map[string]map[string]*TestDetails{}
	for i := range 6 {
		name := fmt.Sprintf("KubeVirt Tests Suite.[sig-compute] log test %d", i)
		id := fmt.Sprintf("%d", 201+i)
		data[name] = map[string]*TestDetails{lane: {
			Failed: 1,
			Jobs:   []FlakefinderJob{{BuildNumber: json.Number(id), Severity: "red", Job: lane}},
		}}
		// Distinct JUnit texts must not cluster; only the shared build-log
		// provisioning error ties the six builds together.
		distinctTexts := []string{
			"assertion timeout while waiting for the disk",
			"unexpected guest agent state reported",
			"device plugin registration missing",
			"console connection refused by the node",
			"migration aborted before completion",
			"hotplug volume never became ready",
		}
		junit := "<testsuites><testsuite>" +
			fmt.Sprintf(`<testcase name=%q><failure message="assertion">%s</failure></testcase>`,
				name, distinctTexts[i]) +
			"</testsuite></testsuites>"
		buildLog := fmt.Sprintf("E0123 10:00:00.%03d virt-handler: failed to sync node worker-%08x", i, uint64(0xdeadbee0)+uint64(i))
		writeWeeklyFeedbackBuild(t, cacheDir, id, "FAILURE", buildLog, junit, day)
	}
	tests := make([]string, 0, len(data))
	for name := range data {
		tests = append(tests, name)
	}
	writeWeeklyFeedbackReport(t, cacheDir, day, tests, data)
	writeWeeklyFeedbackPassingLaneSnapshot(t, cacheDir, lane, day)
	failingServer := httptest.NewServer(http.HandlerFunc(http.NotFound))
	defer failingServer.Close()
	setWeeklyReviewTestGridURL(t, failingServer.URL)

	output := t.TempDir()
	result, err := RunWeeklyTriage(context.Background(), WeeklyTriageOptions{
		Days: 1, EndDate: day, CacheDir: cacheDir, OutputDir: output, Concurrency: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteWeeklyTriage(output, result); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(output, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		SignatureCandidates []struct {
			Signature     string   `json:"signature"`
			FailedIDs     []string `json:"completed_failed_build_ids"`
			Qualifies     bool     `json:"more_than_five_completed_failures"`
			AffectedTests []struct {
				Name string `json:"name"`
			} `json:"affected_tests"`
		} `json:"recurring_signature_candidates"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.SignatureCandidates) != 1 || !decoded.SignatureCandidates[0].Qualifies {
		t.Fatalf("signature candidates = %+v, want one qualifying build-log signature", decoded.SignatureCandidates)
	}
	got := decoded.SignatureCandidates[0]
	if !strings.Contains(got.Signature, "virt-handler: failed to sync node") {
		t.Errorf("signature representative %q lost the stable log-error core", got.Signature)
	}
	if !reflect.DeepEqual(got.FailedIDs, []string{"201", "202", "203", "204", "205", "206"}) {
		t.Errorf("build-log signature builds = %v, want all six", got.FailedIDs)
	}
	if len(got.AffectedTests) != 0 {
		t.Errorf("build-log signatures carry no test names, got %v", got.AffectedTests)
	}
}

func TestWeeklyTriageAbortedBuildsDoNotQualifySignatureCandidates(t *testing.T) {
	day := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	cacheDir := t.TempDir()
	oldLogsDir := logsDir
	logsDir = t.TempDir()
	t.Cleanup(func() { logsDir = oldLogsDir })

	lane := "periodic-compute"
	names := make([]string, 6)
	data := map[string]map[string]*TestDetails{}
	for i := range 6 {
		names[i] = fmt.Sprintf("KubeVirt Tests Suite.[sig-compute] aborted-boundary test %d", i)
		id := fmt.Sprintf("%d", 201+i)
		result := "FAILURE"
		if i == 5 {
			result = "ABORTED"
		}
		data[names[i]] = map[string]*TestDetails{lane: {
			Failed: 1,
			Jobs:   []FlakefinderJob{{BuildNumber: json.Number(id), Severity: "red", Job: lane}},
		}}
		junit := "<testsuites><testsuite>" + weeklyFeedbackTestcaseXML(names[i], weeklyFeedbackSignatureText(i)) + "</testsuite></testsuites>"
		writeWeeklyFeedbackBuild(t, cacheDir, id, result, "", junit, day)
	}
	writeWeeklyFeedbackReport(t, cacheDir, day, names, data)
	writeWeeklyFeedbackPassingLaneSnapshot(t, cacheDir, lane, day)
	failingServer := httptest.NewServer(http.HandlerFunc(http.NotFound))
	defer failingServer.Close()
	setWeeklyReviewTestGridURL(t, failingServer.URL)

	output := t.TempDir()
	result, err := RunWeeklyTriage(context.Background(), WeeklyTriageOptions{
		Days: 1, EndDate: day, CacheDir: cacheDir, OutputDir: output, Concurrency: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteWeeklyTriage(output, result); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(output, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		SignatureCandidates []struct {
			BuildIDs   []string `json:"reported_build_ids"`
			FailedIDs  []string `json:"completed_failed_build_ids"`
			AbortedIDs []string `json:"aborted_build_ids"`
			Qualifies  bool     `json:"more_than_five_completed_failures"`
		} `json:"recurring_signature_candidates"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.SignatureCandidates) != 1 {
		t.Fatalf("signature candidates = %+v, want the six-build cluster including the aborted build", decoded.SignatureCandidates)
	}
	got := decoded.SignatureCandidates[0]
	if got.Qualifies {
		t.Error("an aborted build must not complete a signature cluster")
	}
	if !reflect.DeepEqual(got.FailedIDs, []string{"201", "202", "203", "204", "205"}) {
		t.Errorf("completed failed builds = %v, want the five completed failures", got.FailedIDs)
	}
	if !reflect.DeepEqual(got.AbortedIDs, []string{"206"}) {
		t.Errorf("aborted builds = %v, want build 206", got.AbortedIDs)
	}
	if !reflect.DeepEqual(got.BuildIDs, append(got.FailedIDs, "206")) {
		t.Errorf("reported builds = %v, want all six", got.BuildIDs)
	}
}

func TestWeeklySignatureSimilarityRejectsPrefixOnlyMatches(t *testing.T) {
	migration := normalizeWeeklySignature("tests/migration_test.go:123 timed out after 300s waiting for vm")
	vmirs := normalizeWeeklySignature("tests/vmirs_test.go:456 timed out after 300s waiting for vmirs")
	if weeklySignatureSimilar(migration, vmirs) {
		t.Error("a shared generic timeout prefix must not merge distinct signatures")
	}
	variant := normalizeWeeklySignature("TESTS/MIGRATION_test.go:124 timed out after 301s waiting for vm")
	if !weeklySignatureSimilar(migration, variant) {
		t.Error("masked variants of the same error must still cluster")
	}
}

func TestWeeklyPanicRecoveryRecordsExplicitGap(t *testing.T) {
	gap := ""
	recoverWeeklyGap(&gap, func() { panic("collector explosion") })
	if !strings.Contains(gap, "internal collector panic: collector explosion") {
		t.Errorf("gap = %q, want the recorded panic", gap)
	}
	gap = ""
	recoverWeeklyGap(&gap, func() {})
	if gap != "" {
		t.Errorf("normal completion recorded a gap %q", gap)
	}
}

func TestWeeklyTriageRejectsEmptyTestGridTableAsLaneGap(t *testing.T) {
	day := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"timestamps":[],"column_ids":[],"tests":[]}`)
	}))
	defer server.Close()
	setWeeklyReviewTestGridURL(t, server.URL)
	cache := weeklyCache{dir: t.TempDir(), client: server.Client()}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}

	err := collectWeeklyLane(context.Background(), &cache,
		&WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"},
		day, day.AddDate(0, 0, 1), &inventory)
	if err == nil || !strings.Contains(err.Error(), "no builds") {
		t.Fatalf("got %v, want an explicit empty-table lane gap", err)
	}
	if len(inventory.builds) != 0 || len(inventory.tests) != 0 {
		t.Error("an empty table must not contribute evidence")
	}

	// Replaying the cached empty snapshot offline must fail identically, never panic.
	cache.offline = true
	replayErr := collectWeeklyLane(context.Background(), &cache,
		&WeeklyLane{Name: "periodic-compute", URL: server.URL + "/dashboard#periodic-compute"},
		day, day.AddDate(0, 0, 1), &inventory)
	if replayErr == nil || !strings.Contains(replayErr.Error(), "no builds") {
		t.Fatalf("offline replay got %v, want the identical empty-table gap", replayErr)
	}
}
