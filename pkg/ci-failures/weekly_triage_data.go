package cifailures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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
	raw, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if err := writeWeeklyFile(path, raw); err != nil {
		return nil, err
	}
	return raw, nil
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

func collectWeeklyLane(ctx context.Context, cache *weeklyCache, lane *WeeklyLane, start, end time.Time, inventory *weeklyInventory) error {
	dashboard, tab, err := ParseTestGridURL(lane.URL)
	if err != nil {
		return err
	}
	source := fmt.Sprintf("%s/%s/table?tab=%s", testgridBaseURL, dashboard, url.QueryEscape(tab))
	raw, err := cache.get(ctx, filepath.Join("testgrid", lane.Name+".json"), source)
	if err != nil {
		return err
	}
	var table testGridTableResponse
	if err := json.Unmarshal(raw, &table); err != nil {
		return fmt.Errorf("decode TestGrid: %w", err)
	}
	if table.Timestamps == nil || table.Tests == nil || len(table.ColumnIDs) != len(table.Timestamps) {
		return fmt.Errorf("TestGrid table lacks complete timestamps, column identifiers, or test rows")
	}
	var indices []int
	for i, ts := range table.Timestamps {
		timestamp := time.UnixMilli(ts).UTC()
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
	lane.Opaque = true
	for _, test := range table.Tests {
		infrastructure := strings.HasSuffix(test.Name, ".Pod") ||
			strings.Contains(test.Name, "BeforeSuite") || strings.Contains(test.Name, "AfterSuite")
		if strings.HasSuffix(test.Name, ".Overall") {
			continue
		}
		if !infrastructure {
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
		entry := WeeklyTest{Name: test.Name, Normalized: normalizeWeeklyTest(test.Name), Infrastructure: infrastructure}
		for _, i := range indices {
			if i >= len(flat) {
				entry.Skipped++
				continue
			}
			switch flat[i] {
			case tgStatusPass:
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
	if len(indices) == 0 {
		return fmt.Errorf("no retained TestGrid builds in the requested interval")
	}
	return nil
}
