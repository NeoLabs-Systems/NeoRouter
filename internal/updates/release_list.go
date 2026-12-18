package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

const (
	// releaseListTTL is how long the download page's release list is kept.
	releaseListTTL = 10 * time.Minute
	// releaseListRetry is the pause after a failed load, so visitors cannot
	// make this server hammer GitHub while it refuses.
	releaseListRetry = time.Minute
	// maxReleaseListBytes caps GitHub's answer (100 releases are about 2 MB).
	maxReleaseListBytes = 16 << 20
)

// PublishedRelease is one release on the download page. The keys are GitHub's
// own: on GitHub Pages the page reads the same list from GitHub directly.
type PublishedRelease struct {
	TagName     string           `json:"tag_name"`
	Name        string           `json:"name"`
	Draft       bool             `json:"draft"`
	Prerelease  bool             `json:"prerelease"`
	CreatedAt   string           `json:"created_at"`
	PublishedAt string           `json:"published_at"`
	HTMLURL     string           `json:"html_url"`
	Assets      []PublishedAsset `json:"assets"`
}

// PublishedAsset is one downloadable file of a release.
type PublishedAsset struct {
	Name          string `json:"name"`
	Size          int64  `json:"size"`
	DownloadCount int64  `json:"download_count"`
	DownloadURL   string `json:"browser_download_url"`
}

// releaseList is the last list GitHub answered and when to ask again.
type releaseList struct {
	releases []PublishedRelease
	next     time.Time
	err      error
}

// PublishedReleases lists the newest releases. This server asks GitHub, so a
// visitor's address never reaches it. An old list outlives a failed load.
func (s *Service) PublishedReleases(ctx context.Context) ([]PublishedRelease, error) {
	s.listMu.Lock()
	defer s.listMu.Unlock()
	if s.now().Before(s.list.next) {
		return s.list.releases, s.list.err
	}
	// The answer is for every visitor, so the one who asked may leave.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkTimeout)
	defer cancel()
	releases, err := s.fetchReleases(ctx)
	if err != nil {
		s.log().Warn("The release list could not be loaded", "error", err)
		s.list.next = s.now().Add(releaseListRetry)
		if s.list.releases == nil {
			s.list.err = err
		}
		return s.list.releases, s.list.err
	}
	s.list = releaseList{releases: releases, next: s.now().Add(releaseListTTL)}
	return releases, nil
}

func (s *Service) fetchReleases(ctx context.Context) ([]PublishedRelease, error) {
	client := s.releaseClient()
	base := client.APIBase
	if base == "" {
		base = "https://api.github.com"
	}
	data, err := client.Fetch(ctx, fmt.Sprintf("%s/repos/%s/releases?per_page=100", base, Repo), maxReleaseListBytes)
	if err != nil {
		return nil, err
	}
	releases := []PublishedRelease{}
	if err := json.Unmarshal(data, &releases); err != nil {
		return nil, fmt.Errorf("read the release list: %w", err)
	}
	return releases, nil
}

// PublicRoutes registers the unauthenticated release list of the download page.
func (s *Service) PublicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/public/releases", func(w http.ResponseWriter, r *http.Request) {
		releases, err := s.PublishedReleases(r.Context())
		if err != nil {
			httpserver.WriteError(w, r, s.Log, httpserver.New(http.StatusBadGateway, "RELEASES_UNAVAILABLE",
				"The release list could not be loaded from GitHub."))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, releases)
	})
}
