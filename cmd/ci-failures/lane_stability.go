package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
	"time"

	cifailures "github.com/kubevirt/ci-health/pkg/ci-failures"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

const laneStabilityOutputPath = "output/kubevirt/kubevirt/lane-stability"

//go:embed lane-stability.gomd
var laneStabilityTemplateContent string

var laneStabilityTemplate = template.Must(template.New("lane-stability.md").Parse(laneStabilityTemplateContent))

type laneStabilityReport struct {
	Generated     string
	Days          int
	PeriodStart   string
	PeriodEnd     string
	Threshold     float64
	TotalLanes    int
	LanesWithData int
	NumNoData     int
	Lanes         []cifailures.LaneStabilityLane
	NoDataLanes   []cifailures.LaneStabilityNoData
}

// buildLaneStabilityReport keeps the lanes above the failure-rate threshold
// and renders the header fields that tell a reader how recent the data is.
// The YAML result holds every lane; the Markdown report does not.
func buildLaneStabilityReport(result *cifailures.LaneStabilityResult, threshold float64) (*laneStabilityReport, error) {
	generated, err := time.Parse(time.RFC3339, result.GeneratedAt)
	if err != nil {
		return nil, fmt.Errorf("invalid generated_at %q: %w", result.GeneratedAt, err)
	}
	report := &laneStabilityReport{
		Generated:     generated.UTC().Format("2006-01-02 15:04") + " UTC",
		Days:          result.AnalysisDays,
		PeriodStart:   generated.UTC().AddDate(0, 0, -result.AnalysisDays).Format(time.DateOnly),
		PeriodEnd:     generated.UTC().Format(time.DateOnly),
		Threshold:     threshold,
		TotalLanes:    result.TotalLanes,
		LanesWithData: result.LanesWithData,
		NumNoData:     len(result.NoDataLanes),
		NoDataLanes:   result.NoDataLanes,
	}
	for _, lane := range result.Lanes {
		if lane.FailureRate > threshold {
			report.Lanes = append(report.Lanes, lane)
		}
	}
	return report, nil
}

// writeLaneStabilityReport renders the Markdown report for lanes above the
// threshold into dir at the stable file name and returns the written path.
func writeLaneStabilityReport(dir string, result *cifailures.LaneStabilityResult, threshold float64) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create report directory %s: %w", dir, err)
	}
	path := filepath.Join(dir, "lane-stability.md")
	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("failed to create report file %s: %w", path, err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.WithError(err).Warn("failed closing report file")
		}
	}()
	report, err := buildLaneStabilityReport(result, threshold)
	if err != nil {
		return "", err
	}
	if err := laneStabilityTemplate.Execute(f, report); err != nil {
		return "", fmt.Errorf("failed to render report template: %w", err)
	}
	return path, nil
}

func newLaneStabilityCommand() *cobra.Command {
	var days int
	var minFailureRate float64
	var concurrency int
	cmd := &cobra.Command{
		Use:   "lane-stability",
		Short: "Report the build-level failure rate of every testgrid lane.",
		Long: `Sweep every lane of the kubevirt-periodics and kubevirt-presubmits testgrid
dashboards and compute each lane's build-level failure rate from its
"<tab>.Overall" row, regardless of which tests failed inside the builds.

Periodic e2e lanes run quarantined tests on every run, so their failure rates
include expected failures of known-flaky tests. Presubmit lanes and non-e2e
periodics (unit, conformance, performance, arm64) never run quarantined tests.

Writes all lanes to <output-dir>/lane-stability.yaml and a Markdown report
listing lanes above --min-failure-rate at the stable path
output/kubevirt/kubevirt/lane-stability/lane-stability.md. The report header
states when the page was generated and the data window it covers.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			result, err := cifailures.AnalyzeLaneStability(days, concurrency)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(tmpOutputPath, 0755); err != nil {
				return fmt.Errorf("failed to create output directory: %w", err)
			}
			yamlPath := filepath.Join(tmpOutputPath, "lane-stability.yaml")
			if err := cifailures.WriteLaneStabilityResultYAML(yamlPath, result); err != nil {
				return err
			}
			reportPath, err := writeLaneStabilityReport(laneStabilityOutputPath, result, minFailureRate)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(),
				"wrote lane stability YAML to %s (%d lanes with data, %d without)\nwrote lane stability report to %s\n",
				yamlPath, result.LanesWithData, len(result.NoDataLanes), reportPath); err != nil {
				return fmt.Errorf("failed to write command output: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&days, "days", 14, "Analysis window in days (default 14)")
	cmd.Flags().Float64Var(&minFailureRate, "min-failure-rate", 50, "Report lanes with a failure rate above this percentage (0-100)")
	cmd.Flags().IntVar(&concurrency, "concurrency", 6, "Parallel testgrid fetches (default 6)")
	return cmd
}
