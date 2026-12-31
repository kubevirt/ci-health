package cifailures

import (
	"encoding/json"
	"fmt"
	"html"
	"path/filepath"
	"strings"
)

// WriteWeeklyTriage retains internal machine-readable evidence and writes the
// compact lane outline that the skill annotates with verified tracker pointers.
func WriteWeeklyTriage(outputDir string, result *WeeklyTriageResult) error {
	raw, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	if err := writeWeeklyFile(filepath.Join(outputDir, "report.json"), append(raw, '\n')); err != nil {
		return err
	}
	return writeWeeklyFile(filepath.Join(outputDir, "review.md"), []byte(renderWeeklyTriage(result)))
}

func weeklyMarkdown(text string) string {
	return strings.NewReplacer(
		"\\", "\\\\", "|", "\\|", "`", "\\`", "*", "\\*", "_", "\\_",
		"[", "\\[", "]", "\\]", "\r", " ", "\n", " ",
	).Replace(html.EscapeString(text))
}

func renderWeeklyTriage(result *WeeklyTriageResult) string {
	var review strings.Builder
	overallShare := 100.0
	if result.TotalFailures == 0 {
		overallShare = 0
	}
	fmt.Fprintf(&review, "overall ( ∑=%d, %.2f%% )\n\n", result.TotalFailures, overallShare)
	if len(result.Lanes) == 0 {
		review.WriteString("No lanes qualified.\n")
	}
	for _, lane := range result.Lanes {
		if lane.SelectionReason == "rate" {
			// Small-share lanes selected by lane failure rate; the flake-stats
			// outline never showed them, so report share and rate explicitly.
			fmt.Fprintf(&review, "- [%s](%s) ( ∑=%d, %.2f%% share, %.2f%% lane rate )\n",
				weeklyMarkdown(lane.Name), lane.URL, lane.Failures, lane.Share, lane.LaneFailureRate)
		} else {
			fmt.Fprintf(&review, "- [%s](%s) ( ∑=%d, %.2f%% )\n",
				weeklyMarkdown(lane.Name), lane.URL, lane.Failures, lane.Share)
		}
		if lane.Error != "" {
			review.WriteString("  - investigation incomplete\n")
		}
	}
	return review.String()
}
