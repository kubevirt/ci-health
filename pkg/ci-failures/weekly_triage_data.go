package cifailures

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type weeklyCache struct {
	dir     string
	offline bool
	client  *http.Client
}

func (c *weeklyCache) get(ctx context.Context, key, source string) ([]byte, error) {
	if !filepath.IsLocal(key) {
		return nil, fmt.Errorf("unsafe cache path %q", key)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path := filepath.Join(c.dir, key)
	raw, err := os.ReadFile(path)
	if err == nil {
		return raw, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if c.offline {
		return nil, fmt.Errorf("offline input missing: %s", path)
	}
	if raw, err = c.fetchRaw(ctx, source); err != nil {
		return nil, err
	}
	if err := writeWeeklyFile(path, raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// fetchRaw performs the read-only HTTP GET shared by the cache and the
// window-scoped TestGrid snapshot fetch. It does not persist anything.
func (c *weeklyCache) fetchRaw(ctx context.Context, source string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer closeAndLogErr(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", source, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func writeWeeklyFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".weekly-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	if _, err := file.Write(raw); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// weeklyTestGridSnapshot persists a TestGrid table together with its provenance
// so an exact window can be replayed offline without refetching mutable data.
type weeklyTestGridSnapshot struct {
	FetchedAt time.Time             `json:"fetched_at"`
	Table     testGridTableResponse `json:"table"`
}

var weeklyUnsafeKeyChars = regexp.MustCompile(`[^a-zA-Z0-9_.-]`)
var weeklyKeySanitizer = strings.NewReplacer("/", "_", "\\", "_")

const weeklyKeyTimeLayout = "20060102T150405Z"

// weeklyTestGridKey scopes a TestGrid snapshot cache entry by dashboard, tab,
// and normalized UTC window. The hash suffix keeps distinct dashboards or tabs
// from colliding once unsafe characters are sanitized.
func weeklyTestGridKey(dashboard, tab string, start, end time.Time) string {
	sum := sha256.Sum256([]byte(dashboard + "\x00" + tab))
	return filepath.Join("testgrid", fmt.Sprintf("%s__%s__%s__%s-%s.json",
		weeklyKeySanitizer.Replace(weeklyUnsafeKeyChars.ReplaceAllString(dashboard, "_")),
		weeklyKeySanitizer.Replace(weeklyUnsafeKeyChars.ReplaceAllString(tab, "_")),
		hex.EncodeToString(sum[:8]),
		start.UTC().Format(weeklyKeyTimeLayout), end.UTC().Format(weeklyKeyTimeLayout)))
}

// testGrid returns the window-scoped snapshot for a lane, fetching and
// wrapping a fresh table on a cache miss. Offline mode requires the exact
// snapshot; a missing or legacy lane-only entry is reported, never fetched.
func (c *weeklyCache) testGrid(ctx context.Context, dashboard, tab string, start, end time.Time, source string) (weeklyTestGridSnapshot, error) {
	key := weeklyTestGridKey(dashboard, tab, start, end)
	if !filepath.IsLocal(key) {
		return weeklyTestGridSnapshot{}, fmt.Errorf("unsafe cache path %q", key)
	}
	if err := ctx.Err(); err != nil {
		return weeklyTestGridSnapshot{}, err
	}
	path := filepath.Join(c.dir, key)
	raw, err := os.ReadFile(path)
	if err == nil {
		var snapshot weeklyTestGridSnapshot
		if err := json.Unmarshal(raw, &snapshot); err != nil {
			return weeklyTestGridSnapshot{}, fmt.Errorf("decode cached TestGrid snapshot %s: %w", path, err)
		}
		return snapshot, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return weeklyTestGridSnapshot{}, err
	}
	if c.offline {
		return weeklyTestGridSnapshot{}, fmt.Errorf("offline input missing: %s", path)
	}
	if raw, err = c.fetchRaw(ctx, source); err != nil {
		return weeklyTestGridSnapshot{}, err
	}
	var table testGridTableResponse
	if err := json.Unmarshal(raw, &table); err != nil {
		return weeklyTestGridSnapshot{}, fmt.Errorf("decode TestGrid: %w", err)
	}
	snapshot := weeklyTestGridSnapshot{FetchedAt: time.Now().UTC(), Table: table}
	wrapped, err := json.Marshal(snapshot)
	if err != nil {
		return weeklyTestGridSnapshot{}, err
	}
	if err := writeWeeklyFile(path, wrapped); err != nil {
		return weeklyTestGridSnapshot{}, err
	}
	return snapshot, nil
}

func collectWeeklyLane(ctx context.Context, cache *weeklyCache, lane *WeeklyLane, start, end time.Time, inventory *weeklyInventory) error {
	dashboard, tab, err := ParseTestGridURL(lane.URL)
	if err != nil {
		return err
	}
	source := fmt.Sprintf("%s/%s/table?tab=%s", testgridBaseURL, dashboard, url.QueryEscape(tab))
	snapshot, err := cache.testGrid(ctx, dashboard, tab, start, end, source)
	if err != nil {
		return err
	}
	table := snapshot.Table
	if table.Timestamps == nil || table.Tests == nil || len(table.ColumnIDs) != len(table.Timestamps) {
		return fmt.Errorf("TestGrid table lacks complete timestamps, column identifiers, or test rows")
	}
	if len(table.Timestamps) == 0 {
		return fmt.Errorf("TestGrid table has no builds in the snapshot")
	}
	retainedStart := time.UnixMilli(table.Timestamps[0]).UTC()
	retainedEnd := retainedStart
	var indices []int
	for i, ts := range table.Timestamps {
		timestamp := time.UnixMilli(ts).UTC()
		if timestamp.Before(retainedStart) {
			retainedStart = timestamp
		}
		if timestamp.After(retainedEnd) {
			retainedEnd = timestamp
		}
		if timestamp.Before(start) || !timestamp.Before(end) {
			continue
		}
		indices = append(indices, i)
		if lane.FirstBuild.IsZero() || timestamp.Before(lane.FirstBuild) {
			lane.FirstBuild = timestamp
		}
		if timestamp.After(lane.LastBuild) {
			lane.LastBuild = timestamp
		}
	}
	lane.BuildColumns = len(indices)
	lane.Coverage = &WeeklyTestGridCoverage{
		FetchedAt: snapshot.FetchedAt, RetainedStart: retainedStart, RetainedEnd: retainedEnd,
	}
	lane.Opaque = true
	for _, test := range table.Tests {
		infrastructure := strings.HasSuffix(test.Name, ".Pod") ||
			strings.Contains(test.Name, "BeforeSuite") || strings.Contains(test.Name, "AfterSuite")
		overall := strings.HasSuffix(test.Name, ".Overall")
		if !overall && !infrastructure {
			lane.Opaque = false
		}
		count := 0
		for _, status := range test.Statuses {
			if status.Count < 0 || status.Count > len(table.Timestamps)-count {
				return fmt.Errorf("invalid run-length encoded statuses for %q", test.Name)
			}
			count += status.Count
		}
		flat := expandStatuses(test.Statuses)
		if overall {
			// A failed .Overall column marks the whole job as failed. Register the
			// build for the audit while leaving test rates, opacity, and recurring
			// candidates untouched; Prow remains the authority on the final result.
			for _, i := range indices {
				if i >= len(flat) || (flat[i] != tgStatusFail && flat[i] != tgStatusFlaky) {
					continue
				}
				id := strings.TrimLeft(table.ColumnIDs[i], "\ue000")
				if err := inventory.addBuild(lane.Name, id, 0); err != nil {
					return err
				}
			}
			continue
		}
		entry := WeeklyTest{Name: test.Name, Normalized: normalizeWeeklyTest(test.Name), Infrastructure: infrastructure}
		for _, i := range indices {
			if i >= len(flat) {
				entry.Skipped++
				continue
			}
			switch flat[i] {
			case tgStatusPass, tgStatusPassWithSkips:
				entry.Succeeded++
			case tgStatusFail, tgStatusFlaky:
				entry.Failed++
				id := strings.TrimLeft(table.ColumnIDs[i], "\ue000")
				if err := inventory.add(lane.Name, id, 0, test.Name, false); err != nil {
					return err
				}
				entry.BuildIDs = append(entry.BuildIDs, id)
			default:
				entry.Skipped++
			}
		}
		if entry.Failed == 0 {
			continue
		}
		runs := entry.Failed + entry.Succeeded
		entry.FailureRate = float64(entry.Failed) * 100 / float64(runs)
		entry.HighRate = !infrastructure && entry.Failed*100 > runs*weeklyTestRate
		lane.Tests = append(lane.Tests, entry)
	}
	// Retention can silently truncate the beginning of the requested window.
	// Report that uncertainty without inventing missing runs; sparse in-window
	// builds alone do not prove a gap, and the retained end may legitimately
	// precede the window end for irregular presubmits.
	if retainedStart.After(start) {
		return fmt.Errorf("cannot verify TestGrid coverage of the requested window start: retained history begins at %s", retainedStart.Format(time.RFC3339))
	}
	if len(indices) == 0 {
		return fmt.Errorf("no retained TestGrid builds in the requested interval")
	}
	return nil
}
