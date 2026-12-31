package cifailures

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type WeeklyBuild struct {
	ID             string               `json:"build_id"`
	Lane           string               `json:"lane"`
	PR             int                  `json:"pr,omitempty"`
	URL            string               `json:"url"`
	SourceTests    []string             `json:"source_tests,omitempty"`
	Result         string               `json:"result"`
	Started        time.Time            `json:"started,omitempty"`
	Finished       time.Time            `json:"finished,omitempty"`
	Failures       []WeeklyJUnitFailure `json:"junit_failures,omitempty"`
	PrimaryError   string               `json:"primary_error,omitempty"`
	JUnitAvailable bool                 `json:"junit_available"`
	AnalysisPath   string               `json:"analysis_path,omitempty"`
	K8sPath        string               `json:"k8s_analysis_path,omitempty"`
	Error          string               `json:"error,omitempty"`
	LogError       string               `json:"log_error,omitempty"`
	JUnitError     string               `json:"junit_error,omitempty"`
	K8sError       string               `json:"k8s_error,omitempty"`
}

type WeeklyJUnitFailure struct {
	Name       string `json:"name"`
	Normalized string `json:"normalized_name"`
	Message    string `json:"message,omitempty"`
	Text       string `json:"text"`
}

func resolveWeeklyBuild(ctx context.Context, cache *weeklyCache, build *WeeklyBuild) error {
	if !strings.HasPrefix(build.Lane, "pull-") {
		build.URL = fmt.Sprintf("https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/logs/%s/%s", build.Lane, build.ID)
		return nil
	}
	if build.PR != 0 {
		build.URL = fmt.Sprintf("https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/%d/%s/%s", build.PR, build.Lane, build.ID)
		return nil
	}
	// The existing analyzer's immutable build cache can resolve a URL even when
	// the TestGrid table supplies only a column ID.
	path := filepath.Join(logsDir, build.ID+".yaml")
	if _, err := os.Stat(path); err == nil {
		legacy, err := readBuildLog(path)
		if err != nil {
			return err
		}
		if legacy != nil {
			if err := setWeeklyBuildURL(build, strings.Replace(normalizeJobURL(legacy.ProwJobURL), "https://prow.ci.kubevirt.io/view/gs/", "gs://", 1)); err == nil {
				return nil
			}
		}
	}
	source := fmt.Sprintf("https://storage.googleapis.com/kubevirt-prow/pr-logs/directory/%s/%s.txt", build.Lane, build.ID)
	raw, err := cache.get(ctx, filepath.Join("build-resolution", build.ID+".txt"), source)
	if err != nil {
		return err
	}
	return setWeeklyBuildURL(build, strings.TrimSpace(string(raw)))
}

func setWeeklyBuildURL(build *WeeklyBuild, target string) error {
	parsed, err := url.Parse(target)
	if err != nil {
		return err
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if parsed.Scheme != "gs" || parsed.Host != "kubevirt-prow" ||
		parsed.RawQuery != "" || parsed.Fragment != "" || len(parts) != 6 ||
		parts[0] != "pr-logs" || parts[1] != "pull" || parts[2] != "kubevirt_kubevirt" ||
		parts[4] != build.Lane || parts[5] != build.ID || !weeklyDigits.MatchString(parts[3]) {
		return fmt.Errorf("index target does not match build %s: %q", build.ID, target)
	}
	var pr int
	if _, err := fmt.Sscanf(parts[3], "%d", &pr); err != nil || pr <= 0 {
		return fmt.Errorf("invalid PR number in build index: %q", target)
	}
	build.PR = pr
	build.URL = "https://prow.ci.kubevirt.io/view/gs/" + parsed.Host + parsed.Path
	return nil
}

func loadWeeklyBuildLog(ctx context.Context, cache *weeklyCache, build *WeeklyBuild) (*buildLog, error) {
	legacyPath := filepath.Join(logsDir, build.ID+".yaml")
	if _, err := os.Stat(legacyPath); err == nil {
		legacy, err := readBuildLog(legacyPath)
		if err != nil {
			return nil, err
		}
		if legacy != nil && normalizeJobURL(legacy.ProwJobURL) == build.URL &&
			(legacy.Result == "FAILURE" || legacy.Result == "ABORTED" || legacy.Result == "ERROR" || legacy.Result == "SUCCESS") {
			return legacy, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	base := strings.Replace(build.URL, "https://prow.ci.kubevirt.io/view/gs/", "https://storage.googleapis.com/", 1)
	key := filepath.Join("builds", build.ID)
	raw, err := cache.get(ctx, filepath.Join(key, "finished.json"), base+"/finished.json")
	if err != nil {
		return nil, err
	}
	var finished struct {
		Timestamp int64  `json:"timestamp"`
		Result    string `json:"result"`
		Passed    bool   `json:"passed"`
	}
	if err := json.Unmarshal(raw, &finished); err != nil {
		return nil, err
	}
	if finished.Result != "FAILURE" && finished.Result != "ABORTED" && finished.Result != "ERROR" && finished.Result != "SUCCESS" {
		return nil, fmt.Errorf("build %s has no terminal Prow result", build.ID)
	}
	log := &buildLog{
		ProwJobURL: build.URL, Result: finished.Result, Passed: finished.Passed,
		Finished: time.Unix(finished.Timestamp, 0).UTC(),
	}
	// Do not download logs or K8s artifacts for superseded or unscheduled jobs.
	if finished.Result != "FAILURE" {
		return log, nil
	}
	raw, err = cache.get(ctx, filepath.Join(key, "started.json"), base+"/started.json")
	if err != nil {
		return log, err
	}
	var started struct {
		Timestamp int64 `json:"timestamp"`
	}
	if err := json.Unmarshal(raw, &started); err != nil {
		return log, err
	}
	log.Started = time.Unix(started.Timestamp, 0).UTC()
	raw, err = cache.get(ctx, filepath.Join(key, "build-log.txt"), base+"/build-log.txt")
	if err != nil {
		return log, err
	}
	log.LogContent = string(raw)
	return log, nil
}

func collectWeeklyBuild(ctx context.Context, cache *weeklyCache, options WeeklyTriageOptions, build *WeeklyBuild) {
	if err := ctx.Err(); err != nil {
		build.Error = err.Error()
		return
	}
	if err := resolveWeeklyBuild(ctx, cache, build); err != nil {
		build.Error = err.Error()
		return
	}
	log, err := loadWeeklyBuildLog(ctx, cache, build)
	if log != nil {
		build.Result, build.Started, build.Finished = log.Result, log.Started, log.Finished
	}
	if err != nil {
		build.LogError = err.Error()
	}
	if build.Result == "" {
		build.Error = "final build status unavailable"
		return
	}
	base := strings.Replace(build.URL, "https://prow.ci.kubevirt.io/view/gs/", "https://storage.googleapis.com/", 1)
	// Retain source-reported JUnit failures in aborted jobs as observations only.
	// Pod-only aborts require no further artifact downloads.
	if build.Result == "FAILURE" || (build.Result == "ABORTED" && len(build.SourceTests) != 0) {
		raw, fetchErr := cache.get(ctx, filepath.Join("junit", build.ID+".xml"), base+"/artifacts/junit.functest.xml")
		if fetchErr != nil {
			build.JUnitError = fetchErr.Error()
		} else if build.Failures, err = parseWeeklyJUnit(raw); err != nil {
			build.JUnitError = err.Error()
		} else {
			build.JUnitAvailable = true
		}
	}
	if build.Result != "FAILURE" {
		return
	}
	if log != nil && build.LogError == "" {
		id, err := strconv.Atoi(build.ID)
		if err != nil {
			build.LogError = err.Error()
			return
		}
		analysis := &JobBuildError{
			JobURL: build.URL, BuildID: id,
			Started: log.Started, Finished: log.Finished, Result: log.Result, Passed: log.Passed,
		}
		analysis.BuildLogErrorSnippets = extractErrorSnippets(log.LogContent, build.URL)
		// The extractor puts the selected failure first, but diagnostic- or
		// cleanup-only logs have no selected failure; only primary and
		// fallback ("secondary") roles carry a real failure line.
		if len(analysis.BuildLogErrorSnippets) > 0 {
			switch role := analysis.BuildLogErrorSnippets[0].Role; role {
			case "primary", "secondary":
				build.PrimaryError = analysis.BuildLogErrorSnippets[0].ErrorText
			}
		}
		analysis.Category = string(CategorizeJobBuildError(analysis))
		path := filepath.Join(options.OutputDir, "builds", build.ID, "analysis.yaml")
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			build.LogError = err.Error()
		} else if err := WriteJobBuildErrorsYAML(path, &JobBuildErrors{JobName: build.Lane, BuildErrors: []*JobBuildError{analysis}}); err != nil {
			build.LogError = err.Error()
		} else {
			build.AnalysisPath = path
		}
	}
	if options.WithK8s {
		if err := ctx.Err(); err != nil {
			build.K8sError = err.Error()
			return
		}
		if err := collectWeeklyK8s(options.OutputDir, build); err != nil {
			build.K8sError = err.Error()
		}
	}
}

func collectWeeklyK8s(outputDir string, build *WeeklyBuild) error {
	path := filepath.Join(outputDir, "builds", build.ID, "k8s-analysis.yaml")
	if raw, err := os.ReadFile(path); err == nil {
		var cached K8sAnalysisResult
		if err := yaml.Unmarshal(raw, &cached); err != nil {
			return fmt.Errorf("invalid cached K8s analysis: %w", err)
		}
		if normalizeJobURL(cached.ProwJobURL) != build.URL ||
			strconv.Itoa(cached.BuildID) != build.ID || len(cached.Snapshots) == 0 {
			return fmt.Errorf("cached K8s analysis does not match build %s or has no snapshots", build.ID)
		}
		// Only positively completed analyses are reusable; unmarked or
		// incomplete entries fall through and are retried.
		if cached.Completed {
			build.K8sPath = path
			return nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	result, err := AnalyzeK8s(build.URL)
	if err != nil {
		return err
	}
	if err := WriteK8sAnalysisResultYAML(path, result); err != nil {
		return err
	}
	build.K8sPath = path
	if !result.Completed {
		return fmt.Errorf("kubernetes analysis incomplete: not all artifacts were available")
	}
	return nil
}

func parseWeeklyJUnit(raw []byte) ([]WeeklyJUnitFailure, error) {
	decoder := xml.NewDecoder(strings.NewReader(string(raw)))
	var failures []WeeklyJUnitFailure
	rootSeen := false
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if !rootSeen {
				return nil, fmt.Errorf("JUnit document has no test suite")
			}
			return failures, nil
		}
		if err != nil {
			return nil, fmt.Errorf("decode JUnit: %w", err)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !rootSeen {
			if start.Name.Local != "testsuite" && start.Name.Local != "testsuites" {
				return nil, fmt.Errorf("expected JUnit test suite, got %q", start.Name.Local)
			}
			rootSeen = true
		}
		if start.Name.Local != "testcase" {
			continue
		}
		var test struct {
			Name     string `xml:"name,attr"`
			Failures []struct {
				Message string `xml:"message,attr"`
				Text    string `xml:",chardata"`
			} `xml:"failure"`
			Errors []struct {
				Message string `xml:"message,attr"`
				Text    string `xml:",chardata"`
			} `xml:"error"`
		}
		if err := decoder.DecodeElement(&test, &start); err != nil {
			return nil, err
		}
		for _, failure := range append(test.Failures, test.Errors...) {
			failures = append(failures, WeeklyJUnitFailure{
				Name: test.Name, Normalized: normalizeWeeklyTest(test.Name),
				Message: failure.Message, Text: failure.Text,
			})
		}
	}
}
