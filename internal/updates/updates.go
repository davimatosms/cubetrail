// Package updates finds out whether there is a newer CubeTrail.
package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	latestRelease = "https://cubetrail.vercel.app/version.json" // Published together with the installer.
	downloadPage  = "https://cubetrail.vercel.app/"
	checkInterval = 24 * time.Hour
	retryInterval = 30 * time.Minute // The app often opens before the internet connects.
	checkTimeout  = 10 * time.Second
	maxAnswer     = 1 << 10
)

// Release is a version that the user can download.
type Release struct {
	Version string `json:"version"`
	URL     string `json:"url"`
}

// Checker asks the site at most once a day, and sends nothing about the user.
type Checker struct {
	Current string // Empty in a build made from the source, which never checks.
	address string
	client  *http.Client

	mu        sync.Mutex
	nextCheck time.Time
	newer     *Release
}

// NewChecker returns a checker for the version that is running.
func NewChecker(current string) *Checker {
	return &Checker{Current: current, address: latestRelease, client: &http.Client{Timeout: checkTimeout}}
}

// Newer returns the latest release when it is newer than this one, or nil. After a failure it
// waits less, and keeps the release that it already knew.
func (c *Checker) Newer(ctx context.Context) (*Release, error) {
	if c.Current == "" {
		return nil, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.nextCheck) {
		return c.newer, nil
	}
	latest, err := c.latest(ctx)
	if ctx.Err() != nil {
		return nil, ctx.Err() // The page was closed, which says nothing about the site.
	}
	if err != nil {
		c.nextCheck = time.Now().Add(retryInterval)
		return c.newer, err
	}
	c.nextCheck, c.newer = time.Now().Add(checkInterval), nil
	if isNewer(latest.Version, c.Current) {
		c.newer = latest
	}
	return c.newer, nil
}

func (c *Checker) latest(ctx context.Context) (*Release, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.address, nil)
	if err != nil {
		return nil, fmt.Errorf("check for updates: %w", err)
	}
	request.Header.Set("User-Agent", "CubeTrail")
	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("check for updates: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("check for updates: the site answered %d", response.StatusCode)
	}
	latest := Release{URL: downloadPage} // The address never comes from the answer.
	if err := json.NewDecoder(io.LimitReader(response.Body, maxAnswer)).Decode(&struct {
		Version *string `json:"version"`
	}{&latest.Version}); err != nil {
		return nil, fmt.Errorf("check for updates: %w", err)
	}
	return &latest, nil
}

var versionFormat = regexp.MustCompile(`^\d{1,9}\.\d{1,9}\.\d{1,9}$`)

// isNewer compares versions like 1.2.3. Any other format, such as a preview, is not offered.
func isNewer(candidate, current string) bool {
	if !versionFormat.MatchString(candidate) || !versionFormat.MatchString(current) {
		return false
	}
	return slices.Compare(numbers(candidate), numbers(current)) > 0
}

func numbers(version string) []int {
	var parts []int
	for part := range strings.SplitSeq(version, ".") {
		number, _ := strconv.Atoi(part) // The format was already checked.
		parts = append(parts, number)
	}
	return parts
}
