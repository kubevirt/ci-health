package cifailures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// WriteWeeklyTriage writes machine-readable evidence, a concise investigation
// index, and a separate exhaustive audit. It invents neither causes nor trackers.
func WriteWeeklyTriage(outputDir string, result *WeeklyTriageResult) error {
	raw, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	if err := writeWeeklyFile(filepath.Join(outputDir, "report.json"), append(raw, '\n')); err != nil {
		return err
	}
	review, evidence := renderWeeklyTriage(result)
	for name, content := range map[string]string{"review.md": review, "evidence.md": evidence} {
		if err := writeWeeklyFile(filepath.Join(outputDir, name), []byte(content)); err != nil {
			return err
		}
	}
	return nil
}

func weeklyMarkdown(text string) string {
	return strings.NewReplacer(
		"\\", "\\\\", "|", "\\|", "`", "\\`", "*", "\\*", "_", "\\_",
		"[", "\\[", "]", "\\]", "\r", " ", "\n", " ",
	).Replace(html.EscapeString(text))
}

func weeklyTable(headers []string, rows [][]string) string {
	widths := make([]int, len(headers))
	for _, row := range append([][]string{headers}, rows...) {
		for i, cell := range row {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	var out strings.Builder
	writeRow := func(row []string) {
		out.WriteString("|")
		for i, cell := range row {
			fmt.Fprintf(&out, " %-*s |", widths[i], cell)
		}
		out.WriteByte('\n')
	}
	writeRow(headers)
	separator := make([]string, len(headers))
	for i := range headers {
		separator[i] = strings.Repeat("-", max(3, widths[i]))
	}
	writeRow(separator)
	for _, row := range rows {
		writeRow(row)
	}
	return out.String()
}

func renderWeeklyTriage(result *WeeklyTriageResult) (string, string) {
	var review, evidence bytes.Buffer
	fmt.Fprintf(&review, "# Weekly CI investigation — %s\n\n", result.WindowEnd.AddDate(0, 0, -1).Format("2006-01-02"))
	review.WriteString("**Read-only evidence. No issues/comments were posted. Causes and tracking actions require agent review.**\n\n")
	failed, aborted := 0, 0
	for _, build := range result.Builds {
		if build.Result == "FAILURE" {
			failed++
		}
		if build.Result == "ABORTED" {
			aborted++
		}
	}
	fmt.Fprintf(&review, "Builds inspected: %d (%d FAILURE, %d ABORTED). Offline: %t. Kubernetes stage requested: %t.\n\n",
		len(result.Builds), failed, aborted, result.Offline, result.K8sRequested)
	fmt.Fprintf(&review, "Source days: %s through %s (UTC). TestGrid build-start bounds: [%s, %s).\n\n",
		result.WindowStart.Format("2006-01-02"), result.WindowEnd.AddDate(0, 0, -1).Format("2006-01-02"),
		result.WindowStart.Format("2006-01-02T15:04Z"), result.WindowEnd.Format("2006-01-02T15:04Z"))
	fmt.Fprintf(&review, "%d lanes contribute %d/%d source test failures. Thresholds: lane share >5%%, test failure rate >20%%, recurring candidates >5 completed failed builds.\n\n",
		len(result.Lanes), result.SelectedFailures, result.TotalFailures)
	if len(result.Lanes) == 0 {
		review.WriteString("No lanes qualified.\n\n")
	}
	var laneRows, rateRows, candidateRows [][]string
	for _, lane := range result.Lanes {
		coverage := "unavailable"
		if !lane.FirstBuild.IsZero() {
			coverage = lane.FirstBuild.Format("01-02 15:04") + " to " + lane.LastBuild.Format("01-02 15:04")
		}
		if lane.Opaque {
			coverage += "; per-test results unavailable"
		}
		if lane.Error != "" {
			coverage += "; " + weeklyMarkdown(lane.Error)
		}
		laneRows = append(laneRows, []string{
			"[" + weeklyMarkdown(lane.Name) + "](" + lane.URL + ")",
			strconv.Itoa(lane.Failures), fmt.Sprintf("%.2f%%", lane.Share), coverage,
		})
		for _, test := range lane.Tests {
			if !test.HighRate {
				continue
			}
			rateRows = append(rateRows, []string{
				weeklyMarkdown(lane.Name), weeklyMarkdown(test.Name),
				fmt.Sprintf("%d/%d", test.Failed, test.Failed+test.Succeeded),
				fmt.Sprintf("%.2f%%", test.FailureRate), strconv.Itoa(test.Skipped),
			})
		}
	}
	review.WriteString("## Selected lanes\n\n")
	review.WriteString(weeklyTable([]string{"Lane", "Source failures", "Share", "Observed build starts (UTC)"}, laneRows))
	review.WriteString("\n## Tests above 20%\n\nSkipped/not-run entries are excluded from the denominator. Source inclusion is not the build-start cohort.\n\n")
	review.WriteString(weeklyTable([]string{"Lane", "Test", "Failed / executed", "Failure rate", "Skipped"}, rateRows))
	review.WriteString("\n## Recurring test candidates\n\nNames are not root causes. Inspect all linked build analyses/JUnit errors before consolidating or proposing issues. Aborted and unresolved builds cannot make a candidate qualify.\n\n")
	for _, candidate := range result.Candidates {
		candidateRows = append(candidateRows, []string{
			weeklyMarkdown(candidate.Name), strconv.Itoa(len(candidate.BuildIDs)),
			strconv.Itoa(len(candidate.FailedIDs)), strconv.Itoa(len(candidate.AbortedIDs)),
			strconv.Itoa(len(candidate.UnknownIDs)), strconv.FormatBool(candidate.Qualifies),
		})
	}
	review.WriteString(weeklyTable([]string{"Test/hook", "Reported builds", "FAILURE", "ABORTED", "Other/unknown", ">5 failed"}, candidateRows))
	review.WriteString("\n## Limitations\n\n")
	review.WriteString("- Report inclusion dates and build-start dates select different cohorts.\n- Low sample sizes, quarantine transitions, and mixed failure signatures require review.\n- Missing JUnit/Kubernetes artifacts or empty detector findings do not prove health.\n- Build statuses are checked independently of JUnit: an aborted job may retain a failing testcase.\n")
	for _, warning := range result.Warnings {
		fmt.Fprintf(&review, "- %s\n", weeklyMarkdown(warning))
	}
	review.WriteString("\n[Complete build evidence](evidence.md). Use the skill to produce the final meeting document after diagnosis and publication approval.\n")

	evidence.WriteString("# Weekly CI build evidence\n\n**Read-only collection; no root-cause or publication verdict is implied.**\n\n")
	for _, build := range result.Builds {
		fmt.Fprintf(&evidence, "## Build %s\n\n", build.ID)
		fmt.Fprintf(&evidence, "- Lane: %s\n", weeklyMarkdown(build.Lane))
		if build.URL == "" {
			evidence.WriteString("- Prow URL: unresolved\n")
		} else {
			fmt.Fprintf(&evidence, "- Prow: [%s](%s)\n", build.ID, build.URL)
		}
		status := build.Result
		if status == "" {
			status = "UNKNOWN"
		}
		fmt.Fprintf(&evidence, "- Result: **%s**\n", weeklyMarkdown(status))
		if build.AnalysisPath != "" {
			fmt.Fprintf(&evidence, "- Build-log analysis: `%s`\n", filepath.ToSlash(build.AnalysisPath))
		}
		if build.K8sPath != "" {
			fmt.Fprintf(&evidence, "- Kubernetes analysis: `%s`\n", filepath.ToSlash(build.K8sPath))
		}
		for _, gap := range []string{build.Error, build.LogError, build.JUnitError, build.K8sError} {
			if gap != "" {
				fmt.Fprintf(&evidence, "- Unavailable evidence: %s\n", weeklyMarkdown(gap))
			}
		}
		if build.Result == "ABORTED" {
			evidence.WriteString("- Excluded from completed-failure counts, even when JUnit failures remain.\n")
		}
		evidence.WriteByte('\n')
		for _, failure := range build.Failures {
			fmt.Fprintf(&evidence, "### %s\n\n", weeklyMarkdown(failure.Name))
			text := failure.Message + "\n" + failure.Text
			// Error text is untrusted; choose a fence it cannot terminate.
			longest, current := 2, 0
			for _, r := range text {
				if r == '`' {
					current++
					longest = max(longest, current)
				} else {
					current = 0
				}
			}
			fence := strings.Repeat("`", longest+1)
			fmt.Fprintf(&evidence, "%stext\n%s\n%s\n\n", fence, text, fence)
		}
	}
	return review.String(), evidence.String()
}
