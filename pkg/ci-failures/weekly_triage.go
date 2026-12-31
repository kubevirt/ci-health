package cifailures

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	weeklyLaneShare           = 5
	weeklyLaneRate            = 50.0
	weeklyRateMinExecuted     = 5
	weeklyTestRate            = 20
	weeklyCluster             = 5
	weeklySignatureSimilarity = 0.7
)

// WeeklyTriageOptions configures a read-only collection. EndDate is the last
// inclusive UTC report day. Offline forbids network access, including K8s analysis.
type WeeklyTriageOptions struct {
	Days         int
	EndDate      time.Time
	OutputDir    string
	CacheDir     string
	SourceReport string
	Concurrency  int
	Offline      bool
	WithK8s      bool
}

// WeeklyTriageResult is evidence for the skill, not an automatic root-cause or
// issue-matching verdict. Source inclusion and TestGrid build-start cohorts stay
// separate; a recurring test name is only a candidate for causal clustering.
type WeeklyTriageResult struct {
	Mode                string                     `json:"mode"`
	Offline             bool                       `json:"offline"`
	K8sRequested        bool                       `json:"k8s_requested"`
	WindowStart         time.Time                  `json:"window_start"`
	WindowEnd           time.Time                  `json:"window_end_exclusive"`
	TotalFailures       int                        `json:"total_source_failures"`
	SelectedFailures    int                        `json:"selected_source_failures"`
	Lanes               []WeeklyLane               `json:"lanes"`
	Candidates          []WeeklyCandidate          `json:"recurring_test_candidates"`
	SignatureCandidates []WeeklySignatureCandidate `json:"recurring_signature_candidates,omitempty"`
	Builds              []*WeeklyBuild             `json:"builds"`
	Warnings            []string                   `json:"warnings,omitempty"`
}

type WeeklyLane struct {
	Name            string                  `json:"name"`
	URL             string                  `json:"testgrid_url"`
	Failures        int                     `json:"source_failures"`
	Share           float64                 `json:"source_failure_share"`
	SelectionReason string                  `json:"selection_reason,omitempty"`
	LaneFailureRate float64                 `json:"lane_failure_rate,omitempty"`
	BuildColumns    int                     `json:"build_columns"`
	FirstBuild      time.Time               `json:"first_observed_build,omitempty"`
	LastBuild       time.Time               `json:"last_observed_build,omitempty"`
	Opaque          bool                    `json:"opaque"`
	Tests           []WeeklyTest            `json:"failed_tests"`
	Coverage        *WeeklyTestGridCoverage `json:"testgrid_coverage,omitempty"`
	Error           string                  `json:"error,omitempty"`
}

// WeeklyTestGridCoverage records the provenance of the window-scoped TestGrid
// snapshot behind a lane's rates. The retained bounds describe the unfiltered
// timestamp range the snapshot still holds; they do not prove that builds
// existed or were missing inside the requested window.
type WeeklyTestGridCoverage struct {
	FetchedAt     time.Time `json:"fetched_at"`
	RetainedStart time.Time `json:"retained_start"`
	RetainedEnd   time.Time `json:"retained_end"`
}

type WeeklyTest struct {
	Name           string   `json:"name"`
	Normalized     string   `json:"normalized_name"`
	Failed         int      `json:"failed"`
	Succeeded      int      `json:"succeeded"`
	Skipped        int      `json:"skipped"`
	FailureRate    float64  `json:"failure_rate"`
	HighRate       bool     `json:"high_rate"`
	Infrastructure bool     `json:"infrastructure_entry"`
	BuildIDs       []string `json:"failed_build_ids"`
}

type WeeklyCandidate struct {
	Name       string   `json:"name"`
	BuildIDs   []string `json:"reported_build_ids"`
	FailedIDs  []string `json:"completed_failed_build_ids"`
	AbortedIDs []string `json:"aborted_build_ids,omitempty"`
	UnknownIDs []string `json:"unresolved_build_ids,omitempty"`
	Qualifies  bool     `json:"more_than_five_completed_failures"`
}

// WeeklySignatureCandidate groups builds that share a recurring error
// signature across possibly different test names. It is a candidate for
// causal clustering, not a root-cause verdict; only completed failures
// qualify it.
type WeeklySignatureCandidate struct {
	Signature     string                `json:"signature"`
	BuildIDs      []string              `json:"reported_build_ids"`
	FailedIDs     []string              `json:"completed_failed_build_ids"`
	AbortedIDs    []string              `json:"aborted_build_ids,omitempty"`
	UnknownIDs    []string              `json:"unresolved_build_ids,omitempty"`
	Qualifies     bool                  `json:"more_than_five_completed_failures"`
	AffectedTests []WeeklySignatureTest `json:"affected_tests,omitempty"`
}

type WeeklySignatureTest struct {
	Name     string   `json:"name"`
	BuildIDs []string `json:"build_ids"`
}

type weeklySignatureObservation struct {
	buildID   string
	signature string
	testName  string
}

type weeklyInventory struct {
	builds map[string]*WeeklyBuild
	tests  map[string]map[string]bool
}

var weeklySafeJob = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
var weeklyDigits = regexp.MustCompile(`^[0-9]+$`)
var weeklySpaces = regexp.MustCompile(`\s+`)

func normalizeWeeklyTest(name string) string {
	name = strings.TrimPrefix(name, "KubeVirt Tests Suite.")
	return strings.TrimSpace(weeklySpaces.ReplaceAllString(strings.ReplaceAll(name, "[QUARANTINE]", ""), " "))
}

func (o *WeeklyTriageOptions) validate() error {
	if o.Days < 1 || o.Days > maxDays {
		return fmt.Errorf("days must be between 1 and %d", maxDays)
	}
	if o.Concurrency < 1 || o.Concurrency > 16 {
		return fmt.Errorf("concurrency must be between 1 and 16")
	}
	if o.OutputDir == "" {
		return fmt.Errorf("output directory is required")
	}
	if o.EndDate.IsZero() {
		o.EndDate = time.Now().UTC().AddDate(0, 0, -1)
	}
	o.EndDate = time.Date(o.EndDate.Year(), o.EndDate.Month(), o.EndDate.Day(), 0, 0, 0, 0, time.UTC)
	if o.CacheDir == "" {
		o.CacheDir = filepath.Join(o.OutputDir, "inputs")
	}
	if o.Offline && o.WithK8s {
		return fmt.Errorf("--with-k8s cannot be combined with --offline: the existing K8s analyzer performs network discovery")
	}
	return nil
}

// RunWeeklyTriage collects data using read-only HTTP requests. It never invokes gh or
// exposes a publication operation. Per-lane/build gaps are retained as warnings.
func RunWeeklyTriage(ctx context.Context, options WeeklyTriageOptions) (*WeeklyTriageResult, error) {
	if err := options.validate(); err != nil {
		return nil, err
	}
	cache := weeklyCache{dir: options.CacheDir, offline: options.Offline, client: httpClient}
	end := options.EndDate.AddDate(0, 0, 1)
	start := end.AddDate(0, 0, -options.Days)
	reports := make([]*FlakefinderReport, 0, options.Days)
	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		key := filepath.Join("flakefinder", fmt.Sprintf("flakefinder-%s-024h.json", day.Format(time.DateOnly)))
		raw, err := cache.get(ctx, key, flakefinder24hReportURL("kubevirt", "kubevirt", day))
		if err != nil {
			return nil, fmt.Errorf("source report %s: %w", day.Format(time.DateOnly), err)
		}
		var report FlakefinderReport
		if err := json.Unmarshal(raw, &report); err != nil {
			return nil, fmt.Errorf("decode %s: %w", key, err)
		}
		if report.Tests == nil || report.Data == nil {
			return nil, fmt.Errorf("%s lacks test names or test data", key)
		}
		if report.StartOfReport != day.Format(time.RFC3339) ||
			report.EndOfReport != day.AddDate(0, 0, 1).Add(-time.Second).Format(time.RFC3339) {
			return nil, fmt.Errorf("%s does not cover the requested UTC report day", key)
		}
		for _, name := range report.Tests {
			for _, details := range report.Data[name] {
				if details == nil || details.Failed < 0 {
					return nil, fmt.Errorf("invalid test counts in %s", key)
				}
			}
		}
		reports = append(reports, &report)
	}
	lanes, total := aggregateLaneFailures(reports, regexp.MustCompile(`.*-root$`))
	result := &WeeklyTriageResult{
		Mode: "read-only", Offline: options.Offline, K8sRequested: options.WithK8s,
		WindowStart: start, WindowEnd: end, TotalFailures: total,
	}
	for _, lane := range lanes {
		share := float64(lane.failures) * 100 / float64(total)
		if share <= float64(weeklyLaneShare) {
			continue
		}
		if !weeklySafeJob.MatchString(lane.name) || lane.url == "" {
			return nil, fmt.Errorf("unsupported or unsafe lane name %q", lane.name)
		}
		result.SelectedFailures += lane.failures
		result.Lanes = append(result.Lanes, WeeklyLane{
			Name: lane.name, URL: lane.url, Failures: lane.failures,
			Share: share, SelectionReason: "share",
		})
	}
	// The lane-rate axis uses TestGrid per-test results as the denominator:
	// flakefinder only lists tests that failed somewhere, so its succeeded
	// counts describe a failure-biased sample, not lane executions. Lanes
	// failing nearly every execution stay in the review even when their
	// failure share is below the cut.
	shareSelected := map[string]bool{}
	for _, lane := range result.Lanes {
		shareSelected[lane.Name] = true
	}
	for _, lane := range lanes {
		if shareSelected[lane.name] || lane.url == "" {
			continue
		}
		dashboard, tab, err := ParseTestGridURL(lane.url)
		if err != nil {
			continue
		}
		source := fmt.Sprintf("%s/%s/table?tab=%s", testgridBaseURL, dashboard, url.QueryEscape(tab))
		snapshot, err := cache.testGrid(ctx, dashboard, tab, start, end, source)
		if err != nil {
			result.Warnings = append(result.Warnings, lane.name+": "+err.Error())
			continue
		}
		rate, failed, executed := weeklyLaneRateFromTestGrid(snapshot.Table, start, end)
		if executed == 0 || failed < weeklyRateMinExecuted || rate < weeklyLaneRate {
			continue
		}
		if !weeklySafeJob.MatchString(lane.name) {
			result.Warnings = append(result.Warnings, lane.name+": unsupported or unsafe lane name")
			continue
		}
		result.SelectedFailures += lane.failures
		result.Lanes = append(result.Lanes, WeeklyLane{
			Name: lane.name, URL: lane.url, Failures: lane.failures,
			Share:           float64(lane.failures) * 100 / float64(total),
			SelectionReason: "rate", LaneFailureRate: rate,
		})
	}
	// Source order (failure share) first, then rate-selected lanes by
	// descending lane failure rate.
	slices.SortStableFunc(result.Lanes, func(a, b WeeklyLane) int {
		aShare := a.SelectionReason != "rate"
		bShare := b.SelectionReason != "rate"
		if aShare != bShare {
			if aShare {
				return -1
			}
			return 1
		}
		if aShare {
			return 0
		}
		if a.LaneFailureRate != b.LaneFailureRate {
			if a.LaneFailureRate > b.LaneFailureRate {
				return -1
			}
			return 1
		}
		return 0
	})
	if options.SourceReport != "" {
		raw, err := os.ReadFile(options.SourceReport)
		if err != nil {
			return nil, err
		}
		if err := checkWeeklySourceReport(raw, result); err != nil {
			return nil, err
		}
		if err := writeWeeklyFile(filepath.Join(options.OutputDir, "source-flake-stats.md"), raw); err != nil {
			return nil, err
		}
	}
	inventory := weeklyInventory{builds: map[string]*WeeklyBuild{}, tests: map[string]map[string]bool{}}
	selected := map[string]bool{}
	for _, lane := range result.Lanes {
		selected[lane.Name] = true
	}
	// Always enumerate the full daily source first. Opaque TestGrid lanes cannot
	// replace this inventory, and report inclusion need not match build start time.
	for _, report := range reports {
		for _, name := range report.Tests {
			for lane, details := range report.Data[name] {
				if !selected[lane] || details.Failed == 0 {
					continue
				}
				found := false
				for _, job := range details.Jobs {
					if job.Severity != "red" {
						continue
					}
					if job.Job != "" && job.Job != lane {
						return nil, fmt.Errorf("source job %q does not match lane %q", job.Job, lane)
					}
					found = true
					if err := inventory.add(lane, job.BuildNumber.String(), job.PR, name, true); err != nil {
						return nil, err
					}
				}
				if !found {
					result.Warnings = append(result.Warnings, fmt.Sprintf("%s: source failure %q has no failed-build metadata", lane, name))
				}
			}
		}
	}
	for i := range result.Lanes {
		lane := &result.Lanes[i]
		recoverWeeklyGap(&lane.Error, func() {
			if err := collectWeeklyLane(ctx, &cache, lane, start, end, &inventory); err != nil {
				lane.Error = err.Error()
			}
		})
		if lane.Error != "" {
			result.Warnings = append(result.Warnings, lane.Name+": "+lane.Error)
		}
	}
	for _, id := range sortedWeeklyKeys(inventory.builds) {
		result.Builds = append(result.Builds, inventory.builds[id])
	}
	var wg sync.WaitGroup
	jobs := make(chan *WeeklyBuild)
	for range options.Concurrency {
		wg.Go(func() {
			for build := range jobs {
				recoverWeeklyGap(&build.Error, func() {
					collectWeeklyBuild(ctx, &cache, options, build)
				})
			}
		})
	}
	for _, build := range result.Builds {
		jobs <- build
	}
	close(jobs)
	wg.Wait()
	for _, build := range result.Builds {
		for _, gap := range []string{build.Error, build.LogError, build.K8sError} {
			if gap != "" {
				result.Warnings = append(result.Warnings, build.ID+": "+gap)
			}
		}
		if build.Result == "FAILURE" && build.JUnitError != "" {
			result.Warnings = append(result.Warnings, build.ID+": "+build.JUnitError)
		}
	}
	collectWeeklySignatureCandidates(result, &inventory)
	for _, name := range sortedWeeklyKeys(inventory.tests) {
		ids := sortedWeeklyKeys(inventory.tests[name])
		if len(ids) <= weeklyCluster {
			continue
		}
		candidate := WeeklyCandidate{Name: name, BuildIDs: ids}
		for _, id := range ids {
			switch inventory.builds[id].Result {
			case "FAILURE":
				candidate.FailedIDs = append(candidate.FailedIDs, id)
			case "ABORTED":
				candidate.AbortedIDs = append(candidate.AbortedIDs, id)
			default:
				candidate.UnknownIDs = append(candidate.UnknownIDs, id)
			}
		}
		candidate.Qualifies = len(candidate.FailedIDs) > weeklyCluster
		result.Candidates = append(result.Candidates, candidate)
	}
	slices.Sort(result.Warnings)
	result.Warnings = slices.Compact(result.Warnings)
	return result, nil
}

func sortedWeeklyKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// recoverWeeklyGap converts a panic in fn into an explicit evidence gap so a
// single broken lane or build cannot abort the whole collection run. The gap
// is loud: it lands in the result warnings and forces the nonzero exit.
func recoverWeeklyGap(gap *string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			*gap = fmt.Sprintf("internal collector panic: %v", r)
		}
	}()
	fn()
}

var (
	weeklySignatureHex    = regexp.MustCompile(`[0-9a-f]{8,}`)
	weeklySignatureDigits = regexp.MustCompile(`[0-9]+`)
	weeklySignatureSpace  = regexp.MustCompile(`\s+`)
)

// normalizeWeeklySignature masks variable tokens (hex identifiers, numbers,
// timestamps) and collapses whitespace so structurally equal errors cluster
// deterministically regardless of build-specific values.
func normalizeWeeklySignature(text string) string {
	text = strings.ToLower(text)
	text = weeklySignatureHex.ReplaceAllString(text, "<hex>")
	text = weeklySignatureDigits.ReplaceAllString(text, "<n>")
	text = weeklySignatureSpace.ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	if runes := []rune(text); len(runes) > 256 {
		return string(runes[:256])
	}
	return text
}

// weeklyLaneRateFromTestGrid computes the non-quarantine per-test failure
// rate from TestGrid statuses inside the window. Job-level rows (.Overall,
// .Pod, suite setup/teardown) and quarantined tests are excluded from both
// numerator and denominator.
func weeklyLaneRateFromTestGrid(table testGridTableResponse, start, end time.Time) (rate float64, failed, executed int) {
	for _, test := range table.Tests {
		if strings.HasSuffix(test.Name, ".Overall") || strings.HasSuffix(test.Name, ".Pod") ||
			strings.Contains(test.Name, "BeforeSuite") || strings.Contains(test.Name, "AfterSuite") ||
			strings.Contains(test.Name, "[QUARANTINE]") {
			continue
		}
		flat := expandStatuses(test.Statuses)
		for i, ts := range table.Timestamps {
			timestamp := time.UnixMilli(ts).UTC()
			if timestamp.Before(start) || !timestamp.Before(end) || i >= len(flat) {
				continue
			}
			switch flat[i] {
			case tgStatusFail, tgStatusFlaky:
				failed++
				executed++
			case tgStatusPass, tgStatusPassWithSkips:
				executed++
			}
		}
	}
	if executed > 0 {
		rate = float64(failed) * 100 / float64(executed)
	}
	return
}

// weeklySignatureShingles builds the word trigram set of a normalized
// signature; very short texts fall back to their word set.
func weeklySignatureShingles(text string) map[string]bool {
	words := strings.Fields(text)
	shingles := map[string]bool{}
	for i := range max(0, len(words)-2) {
		shingles[words[i]+" "+words[i+1]+" "+words[i+2]] = true
	}
	if len(shingles) == 0 {
		for _, word := range words {
			shingles[word] = true
		}
	}
	return shingles
}

// weeklySignatureSimilar reports whether two normalized signatures share
// enough content trigrams. Unlike prefix-weighted string distance, trigram
// Jaccard requires overlapping content throughout, so a shared generic
// prefix (a timeout boilerplate) cannot merge distinct failures.
func weeklySignatureSimilar(a, b string) bool {
	shinglesA, shinglesB := weeklySignatureShingles(a), weeklySignatureShingles(b)
	if len(shinglesA) == 0 || len(shinglesB) == 0 {
		return false
	}
	shared := 0
	for shingle := range shinglesA {
		if shinglesB[shingle] {
			shared++
		}
	}
	union := len(shinglesA) + len(shinglesB) - shared
	return float64(shared)/float64(union) >= weeklySignatureSimilarity
}

// collectWeeklySignatureCandidates clusters normalized JUnit failure texts and
// primary build-log errors across builds, independent of test names. Trigram
// Jaccard similarity keeps generic prefixes from merging distinct failures;
// one build counted once per signature still requires more than five
// completed failures.
func collectWeeklySignatureCandidates(result *WeeklyTriageResult, inventory *weeklyInventory) {
	var observations []weeklySignatureObservation
	for _, build := range result.Builds {
		for _, failure := range build.Failures {
			if signature := normalizeWeeklySignature(failure.Message + " " + failure.Text); signature != "" {
				observations = append(observations, weeklySignatureObservation{
					buildID: build.ID, signature: signature, testName: failure.Name,
				})
			}
		}
		if signature := normalizeWeeklySignature(build.PrimaryError); signature != "" {
			observations = append(observations, weeklySignatureObservation{buildID: build.ID, signature: signature})
		}
	}
	slices.SortFunc(observations, func(a, b weeklySignatureObservation) int {
		if c := strings.Compare(a.buildID, b.buildID); c != 0 {
			return c
		}
		if c := strings.Compare(a.testName, b.testName); c != 0 {
			return c
		}
		return strings.Compare(a.signature, b.signature)
	})
	type signatureCluster struct {
		representative string
		observations   []weeklySignatureObservation
	}
	var clusters []*signatureCluster
	for _, observation := range observations {
		placed := false
		for _, cluster := range clusters {
			if weeklySignatureSimilar(cluster.representative, observation.signature) {
				cluster.observations = append(cluster.observations, observation)
				placed = true
				break
			}
		}
		if !placed {
			clusters = append(clusters, &signatureCluster{
				representative: observation.signature,
				observations:   []weeklySignatureObservation{observation},
			})
		}
	}
	for _, cluster := range clusters {
		buildIDs := map[string]bool{}
		for _, observation := range cluster.observations {
			buildIDs[observation.buildID] = true
		}
		if len(buildIDs) <= weeklyCluster {
			continue
		}
		candidate := WeeklySignatureCandidate{Signature: cluster.representative}
		tests := map[string]map[string]bool{}
		for _, id := range sortedWeeklyKeys(buildIDs) {
			candidate.BuildIDs = append(candidate.BuildIDs, id)
			switch inventory.builds[id].Result {
			case "FAILURE":
				candidate.FailedIDs = append(candidate.FailedIDs, id)
			case "ABORTED":
				candidate.AbortedIDs = append(candidate.AbortedIDs, id)
			default:
				candidate.UnknownIDs = append(candidate.UnknownIDs, id)
			}
		}
		candidate.Qualifies = len(candidate.FailedIDs) > weeklyCluster
		for _, observation := range cluster.observations {
			if observation.testName == "" {
				continue
			}
			if tests[observation.testName] == nil {
				tests[observation.testName] = map[string]bool{}
			}
			tests[observation.testName][observation.buildID] = true
		}
		for _, name := range sortedWeeklyKeys(tests) {
			candidate.AffectedTests = append(candidate.AffectedTests, WeeklySignatureTest{
				Name: name, BuildIDs: sortedWeeklyKeys(tests[name]),
			})
		}
		result.SignatureCandidates = append(result.SignatureCandidates, candidate)
	}
}

func (i *weeklyInventory) addBuild(lane, id string, pr int) error {
	if !weeklySafeJob.MatchString(lane) || !weeklyDigits.MatchString(id) || pr < 0 {
		return fmt.Errorf("invalid build metadata: lane=%q build=%q pr=%d", lane, id, pr)
	}
	value, err := strconv.ParseInt(id, 10, 64)
	if err != nil || value <= 0 {
		return fmt.Errorf("invalid positive signed 64-bit build number %q", id)
	}
	build := i.builds[id]
	if build == nil {
		build = &WeeklyBuild{ID: id, Lane: lane, PR: pr}
		i.builds[id] = build
	} else if build.Lane != lane || (build.PR != 0 && pr != 0 && build.PR != pr) {
		return fmt.Errorf("conflicting metadata for build %s", id)
	}
	if pr != 0 {
		build.PR = pr
	}
	return nil
}

func (i *weeklyInventory) add(lane, id string, pr int, name string, source bool) error {
	if err := i.addBuild(lane, id, pr); err != nil {
		return err
	}
	name = normalizeWeeklyTest(name)
	if source && !slices.Contains(i.builds[id].SourceTests, name) {
		i.builds[id].SourceTests = append(i.builds[id].SourceTests, name)
		slices.Sort(i.builds[id].SourceTests)
	}
	if i.tests[name] == nil {
		i.tests[name] = map[string]bool{}
	}
	i.tests[name][id] = true
	return nil
}

var weeklySourceTotal = regexp.MustCompile(`overall[^\r\n]*∑=(\d+),`)
var weeklySourceLane = regexp.MustCompile(`\[([^]]+)\]\([^)\r\n]+\)[^\r\n]*∑=(\d+),`)

func checkWeeklySourceReport(raw []byte, result *WeeklyTriageResult) error {
	match := weeklySourceTotal.FindSubmatch(raw)
	if match == nil {
		return fmt.Errorf("source Markdown has no overall failure total")
	}
	total, err := strconv.Atoi(string(match[1]))
	if err != nil || total != result.TotalFailures {
		return fmt.Errorf("source Markdown total does not match the fetched daily reports")
	}
	counts := map[string]int{}
	for _, match := range weeklySourceLane.FindAllSubmatch(raw, -1) {
		count, err := strconv.Atoi(string(match[2]))
		if err != nil {
			return err
		}
		counts[string(match[1])] = count
	}
	for _, lane := range result.Lanes {
		if lane.SelectionReason == "rate" {
			// Rate-selected lanes are small-share lanes the flake-stats
			// Markdown omits from its displayed outline.
			continue
		}
		if counts[lane.Name] != lane.Failures {
			return fmt.Errorf("source Markdown and daily reports disagree for %s", lane.Name)
		}
	}
	return nil
}
