package main

import (
	"fmt"
	"path/filepath"
	"time"

	cifailures "github.com/kubevirt/ci-health/pkg/ci-failures"
	"github.com/spf13/cobra"
)

func newWeeklyTriageCommand() *cobra.Command {
	options := cifailures.WeeklyTriageOptions{}
	var endDate string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "weekly-triage",
		Short: "Collect the weekly lane/build evidence without writing to GitHub.",
		Long: `Reconcile complete daily flakefinder reports with ordered TestGrid data,
audit every reported failed build plus failed .Overall job columns, cluster
recurring error signatures across test names, and write report.json and a
compact lane outline in review.md. Lanes qualify by failure share or by lane
failure rate. Detailed evidence stays in the internal JSON and analysis files.
TestGrid snapshots are cached per requested window and replayed exactly
offline. This command cannot create issues or comments; diagnosis and approved
publication remain the skill's responsibility.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !dryRun {
				return fmt.Errorf("weekly-triage is read-only; --dry-run=false is not supported")
			}
			if endDate != "" {
				var err error
				options.EndDate, err = time.Parse(time.DateOnly, endDate)
				if err != nil {
					return fmt.Errorf("invalid end-date: %w", err)
				}
			}
			if options.OutputDir == "" {
				options.OutputDir = filepath.Join(tmpOutputPath, "weekly-triage")
			}
			result, err := cifailures.RunWeeklyTriage(cmd.Context(), options)
			if err != nil {
				return err
			}
			if err := cifailures.WriteWeeklyTriage(options.OutputDir, result); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "wrote weekly triage to %s\n", options.OutputDir); err != nil {
				return fmt.Errorf("write command output: %w", err)
			}
			if len(result.Warnings) != 0 {
				return fmt.Errorf("weekly triage has %d evidence gaps; inspect report.json and review.md", len(result.Warnings))
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&options.Days, "days", 14, "Number of daily reports (1-28)")
	cmd.Flags().StringVar(&endDate, "end-date", "", "Last inclusive report day in UTC (YYYY-MM-DD; default yesterday)")
	cmd.Flags().StringVar(&options.SourceReport, "source-report", "", "Verify the original flake-stats Markdown totals and selected lanes")
	cmd.Flags().StringVar(&options.OutputDir, "output-dir", "", "Output directory (default session's weekly-triage directory)")
	cmd.Flags().StringVar(&options.CacheDir, "cache-dir", "", "Raw input cache (default <output-dir>/inputs)")
	cmd.Flags().IntVar(&options.Concurrency, "concurrency", 4, "Maximum parallel build analyses (1-16)")
	cmd.Flags().BoolVar(&options.Offline, "offline", false, "Use cached inputs and existing build-log caches only; never access the network")
	cmd.Flags().BoolVar(&options.WithK8s, "with-k8s", false, "Also run the existing Kubernetes analyzer for completed failed builds")
	cmd.Flags().BoolVar(&dryRun, "dry-run", true, "Read-only operation; false is not supported")
	return cmd
}
