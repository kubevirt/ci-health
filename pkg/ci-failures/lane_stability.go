package cifailures

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

// Build-level classification of the TestGrid "<tab>.Overall" row: statuses
// counted as a passed or a failed build for the lane failure rate. Values in
// neither set (NO_RESULT, RUNNING, CATEGORIZED_ABORT, UNKNOWN, CANCEL,
// BLOCKED) are excluded from the denominator so aborted presubmit builds do
// not inflate the rate.
var (
	laneStabilityPassStatuses = map[int]bool{
		tgStatusPass:           true,
		tgStatusPassWithErrors: true,
		tgStatusPassWithSkips:  true,
		tgStatusBuildPassed:    true,
	}
	laneStabilityFailStatuses = map[int]bool{
		tgStatusTimedOut:        true,
		tgStatusCategorizedFail: true,
		tgStatusBuildFail:       true,
		tgStatusFail:            true,
		tgStatusFlaky:           true,
		tgStatusToolFail:        true,
	}
)

type LaneStabilityResult struct {
	ReportDate    string                `yaml:"report_date"`
	GeneratedAt   string                `yaml:"generated_at"`
	AnalysisDays  int                   `yaml:"analysis_days"`
	TotalLanes    int                   `yaml:"total_lanes"`
	LanesWithData int                   `yaml:"lanes_with_data"`
	Lanes         []LaneStabilityLane   `yaml:"lanes"`
	NoDataLanes   []LaneStabilityNoData `yaml:"no_data_lanes"`
}

type LaneStabilityLane struct {
	Name        string  `yaml:"name"`
	Dashboard   string  `yaml:"dashboard"`
	TestGridURL string  `yaml:"testgrid_url"`
	Passed      int     `yaml:"passed"`
	Failed      int     `yaml:"failed"`
	Excluded    int     `yaml:"excluded"`
	Builds      int     `yaml:"builds"`
	FailureRate float64 `yaml:"failure_rate"`
	WindowStart string  `yaml:"window_start"`
	WindowEnd   string  `yaml:"window_end"`
}

type LaneStabilityNoData struct {
	Name        string `yaml:"name"`
	Dashboard   string `yaml:"dashboard"`
	TestGridURL string `yaml:"testgrid_url"`
	Reason      string `yaml:"reason"`
}

func testgridTabURL(dashboard, tab string) string {
	return fmt.Sprintf("%s/%s#%s", testgridBaseURL, dashboard, tab)
}

// AnalyzeLaneStability sweeps every lane of the configured testgrid
// dashboards and computes each lane's build-level failure rate from its
// "<tab>.Overall" row, regardless of which tests failed inside the builds.
// Lanes whose table cannot yield a rate are collected in NoDataLanes.
func AnalyzeLaneStability(days, concurrency int) (*LaneStabilityResult, error) {
	if days < 1 {
		return nil, fmt.Errorf("days must be positive, got %d", days)
	}
	if concurrency < 1 {
		return nil, fmt.Errorf("concurrency must be positive, got %d", concurrency)
	}

	now := time.Now().UTC()
	result := &LaneStabilityResult{
		ReportDate:   now.Format(time.DateOnly),
		GeneratedAt:  now.Format(time.RFC3339),
		AnalysisDays: days,
	}

	type laneKey struct{ dashboard, tab string }
	var lanes []laneKey
	for _, dashboard := range testgridDashboards {
		summary, err := fetchDashboardSummary(dashboard)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch summary for %s: %w", dashboard, err)
		}
		for tab := range summary {
			lanes = append(lanes, laneKey{dashboard: dashboard, tab: tab})
		}
	}
	result.TotalLanes = len(lanes)

	var mu sync.Mutex
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for _, key := range lanes {
		wg.Add(1)
		go func(key laneKey) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			entry, noData, err := analyzeLaneStability(key.dashboard, key.tab, days)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				log.WithError(err).Warnf("lane-stability: skipping %s/%s", key.dashboard, key.tab)
				result.NoDataLanes = append(result.NoDataLanes, LaneStabilityNoData{
					Name:        key.tab,
					Dashboard:   key.dashboard,
					TestGridURL: testgridTabURL(key.dashboard, key.tab),
					Reason:      err.Error(),
				})
				return
			}
			if noData != nil {
				result.NoDataLanes = append(result.NoDataLanes, *noData)
				return
			}
			result.Lanes = append(result.Lanes, *entry)
		}(key)
	}
	wg.Wait()

	sort.Slice(result.Lanes, func(i, j int) bool {
		if result.Lanes[i].FailureRate != result.Lanes[j].FailureRate {
			return result.Lanes[i].FailureRate > result.Lanes[j].FailureRate
		}
		return result.Lanes[i].Name < result.Lanes[j].Name
	})
	sort.Slice(result.NoDataLanes, func(i, j int) bool {
		return result.NoDataLanes[i].Name < result.NoDataLanes[j].Name
	})
	result.LanesWithData = len(result.Lanes)
	return result, nil
}

// analyzeLaneStability computes the build-level stability of one lane from
// its ".Overall" row. It returns a no-data entry instead of a lane when the
// table cannot yield a failure rate for the window.
func analyzeLaneStability(dashboard, tab string, days int) (*LaneStabilityLane, *LaneStabilityNoData, error) {
	table, err := fetchTestGridTable(dashboard, tab)
	if err != nil {
		return nil, nil, err
	}
	url := testgridTabURL(dashboard, tab)
	if len(table.Timestamps) == 0 {
		return nil, laneNoData(dashboard, tab, url, "empty testgrid table"), nil
	}

	var overall *testGridTest
	for i := range table.Tests {
		if strings.HasSuffix(table.Tests[i].Name, ".Overall") {
			overall = &table.Tests[i]
			break
		}
	}
	if overall == nil {
		return nil, laneNoData(dashboard, tab, url, "missing .Overall row"), nil
	}

	flat := expandStatuses(overall.Statuses)
	validIndices, _, _ := filterColumnsInRange(table.Timestamps, days)

	entry := LaneStabilityLane{Name: tab, Dashboard: dashboard, TestGridURL: url}
	var first, last int64
	var haveWindow bool
	for _, idx := range validIndices {
		ts := table.Timestamps[idx]
		if !haveWindow || ts < first {
			first, haveWindow = ts, true
		}
		if ts > last {
			last = ts
		}
		if idx >= len(flat) {
			entry.Excluded++
			continue
		}
		switch status := flat[idx]; {
		case laneStabilityPassStatuses[status]:
			entry.Passed++
		case laneStabilityFailStatuses[status]:
			entry.Failed++
		default:
			entry.Excluded++
		}
	}

	entry.Builds = entry.Passed + entry.Failed
	if entry.Builds == 0 {
		return nil, laneNoData(dashboard, tab, url, fmt.Sprintf("no completed builds in the last %d days", days)), nil
	}
	entry.FailureRate = float64(entry.Failed) / float64(entry.Builds) * 100.0
	entry.WindowStart = time.UnixMilli(first).UTC().Format(time.DateOnly)
	entry.WindowEnd = time.UnixMilli(last).UTC().Format(time.DateOnly)
	return &entry, nil, nil
}

func laneNoData(dashboard, tab, url, reason string) *LaneStabilityNoData {
	return &LaneStabilityNoData{Name: tab, Dashboard: dashboard, TestGridURL: url, Reason: reason}
}

func WriteLaneStabilityResultYAML(outputPath string, result *LaneStabilityResult) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", outputPath, err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.WithError(err).Warn("failed closing output file")
		}
	}()

	encoder := yaml.NewEncoder(f)
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("failed to encode YAML: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("failed to flush YAML: %w", err)
	}
	return nil
}
