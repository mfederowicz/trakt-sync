// Package handlers used to handle module actions
package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/test"
	"github.com/mfederowicz/trakt-sync/trakt"
)

func TestSyncProgressHandlers(t *testing.T) {
	tests := []struct {
		name     string
		handler  Handler
		options  str.Options
		wantCall string
		wantErr  string
	}{
		{
			name:     "up next",
			handler:  SyncGetUpNextHandler{},
			options:  str.Options{Action: consts.GetUpNext},
			wantCall: "/sync/progress/up_next?page=1",
		},
		{
			name:     "up next with stats, sort and extended",
			handler:  SyncGetUpNextHandler{},
			options:  str.Options{Action: consts.GetUpNext, IncludeStats: true, LifetimeStats: true, SortBy: "added", SortHow: "desc", ExtendedInfo: "full"},
			wantCall: "/sync/progress/up_next?extended=full&include_stats=true&lifetime_stats=true&page=1&sort_by=added&sort_how=desc",
		},
		{
			name:     "up next ignores watched-only filters",
			handler:  SyncGetUpNextHandler{},
			options:  str.Options{Action: consts.GetUpNext, HideCompleted: true, OnlyRewatching: true},
			wantCall: "/sync/progress/up_next?page=1",
		},
		{
			name:     "watched progress with filters",
			handler:  SyncGetWatchedProgressHandler{},
			options:  str.Options{Action: consts.GetWatchedProgress, HideCompleted: true, OnlyRewatching: true, PerPage: 50},
			wantCall: "/sync/progress/watched?hide_completed=true&limit=50&only_rewatching=true&page=1",
		},
		{
			name:     "watched progress ignores include_stats",
			handler:  SyncGetWatchedProgressHandler{},
			options:  str.Options{Action: consts.GetWatchedProgress, IncludeStats: true},
			wantCall: "/sync/progress/watched?page=1",
		},
		{
			name:     "up next nitro",
			handler:  SyncGetUpNextNitroHandler{},
			options:  str.Options{Action: consts.GetUpNextNitro},
			wantCall: "/sync/progress/up_next_nitro?page=1",
		},
		{
			name:    "up next nitro with every filter",
			handler: SyncGetUpNextNitroHandler{},
			options: str.Options{
				Action: consts.GetUpNextNitro, Intent: "start", WatchNow: "free_all", Genres: "action", Subgenres: "heist",
				Years: "2020", Ratings: "75-100", MediaStartDate: "2026-01-01", MediaEndDate: "2026-12-31", Runtimes: "30-60",
				Countries: "us", Certifications: "tv-14", SortBy: "added", SortHow: "desc", PerPage: 20,
				Parental: str.ParentalGuide{Nudity: "0-1", Violence: "0-2", Profanity: "0-1", Alcohol: "0-3", Frightening: "1-2", IncludeUnrated: true},
			},
			wantCall: "/sync/progress/up_next_nitro?certifications=tv-14&countries=us&end_date=2026-12-31&genres=action&intent=start&limit=20" +
				"&page=1&parental_alcohol=0-3&parental_frightening=1-2&parental_include_unrated=true&parental_nudity=0-1&parental_profanity=0-1&parental_violence=0-2" +
				"&ratings=75-100&runtimes=30-60&sort_by=added&sort_how=desc&start_date=2026-01-01&subgenres=heist&watchnow=free_all&years=2020",
		},
		{
			name:     "up next nitro ignores progress-only flags",
			handler:  SyncGetUpNextNitroHandler{},
			options:  str.Options{Action: consts.GetUpNextNitro, IncludeStats: true, HideCompleted: true, ExtendedInfo: "full"},
			wantCall: "/sync/progress/up_next_nitro?page=1",
		},
		{
			name:    "up next nitro intent not in contract",
			handler: SyncGetUpNextNitroHandler{},
			options: str.Options{Action: consts.GetUpNextNitro, Intent: "paused"},
			wantErr: "intent 'paused' is not valid",
		},
		{
			name:    "up next nitro watchnow not in contract",
			handler: SyncGetUpNextNitroHandler{},
			options: str.Options{Action: consts.GetUpNextNitro, WatchNow: "rent"},
			wantErr: "watchnow 'rent' is not valid",
		},
		{
			name:    "up next nitro parental range out of 0-3",
			handler: SyncGetUpNextNitroHandler{},
			options: str.Options{Action: consts.GetUpNextNitro, Parental: str.ParentalGuide{Profanity: "1-9"}},
			wantErr: "parental_profanity '1-9' is not valid",
		},
		{
			name:    "watched progress with both hide filters",
			handler: SyncGetWatchedProgressHandler{},
			options: str.Options{Action: consts.GetWatchedProgress, HideCompleted: true, HideNotCompleted: true},
			wantErr: consts.HideBothProgressMsg,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := setup(t)
			defer s.Teardown()

			calls := []string{}
			s.Mux.HandleFunc("/sync/progress/", func(w http.ResponseWriter, r *http.Request) {
				test.AssertMethod(t, r, http.MethodGet)
				calls = append(calls, r.URL.Path+"?"+r.URL.RawQuery)
				test.SafeFprint(w, `[{"show":{"title":"Reacher"},"progress":{"aired":24,"completed":20}}]`)
			})

			options := tt.options
			options.Module = consts.Sync
			options.Output = filepath.Join(t.TempDir(), "out.json")
			err := tt.handler.Handle(&options, s.Client)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error is %v, want it to contain %q", err, tt.wantErr)
				}
				test.AssertNoDiff(t, []string{}, calls)
				return
			}
			test.AssertNilError(t, err)
			test.AssertNoDiff(t, []string{tt.wantCall}, calls)
			data, readErr := os.ReadFile(options.Output)
			test.AssertNilError(t, readErr)
			if !strings.Contains(string(data), `"title": "Reacher"`) {
				t.Errorf("output %s does not contain the show", data)
			}
		})
	}
}

func TestSyncProgressHandlerPages(t *testing.T) {
	s := setup(t)
	defer s.Teardown()

	pages := []string{}
	s.Mux.HandleFunc("/sync/progress/watched", func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		w.Header().Set(trakt.HeaderPaginationPage, page)
		w.Header().Set(trakt.HeaderPaginationPageCount, "2")
		test.SafeFprint(w, `[{"show":{"title":"Reacher"}}]`)
	})

	options := str.Options{Module: consts.Sync, Action: consts.GetWatchedProgress, Output: filepath.Join(t.TempDir(), "out.json")}
	test.AssertNilError(t, SyncGetWatchedProgressHandler{}.Handle(&options, s.Client))
	test.AssertNoDiff(t, []string{"1", "2"}, pages)
}

// TestSyncUpNextPagesUntilEmpty checks that up next and up next nitro ignore the placeholder X-Pagination-*-Count
// headers Trakt sends on these routes and page until an empty page, or until -pages_limit.
func TestSyncUpNextPagesUntilEmpty(t *testing.T) {
	tests := []struct {
		name       string
		handler    Handler
		path       string
		pagesLimit int
		full       int // pages 1..full hold a show, later pages are empty
		wantPages  []string
		wantShows  int
		wantNotice bool
	}{
		{name: "up next goes past a page count that says it is the last page", handler: SyncGetUpNextHandler{}, path: "/sync/progress/up_next",
			full: 2, wantPages: []string{"1", "2", "3"}, wantShows: 2},
		{name: "up next nitro goes past a page count that says it is the last page", handler: SyncGetUpNextNitroHandler{}, path: "/sync/progress/up_next_nitro",
			full: 2, wantPages: []string{"1", "2", "3"}, wantShows: 2},
		{name: "up next stops at pages_limit", handler: SyncGetUpNextHandler{}, path: "/sync/progress/up_next",
			pagesLimit: 3, full: 10, wantPages: []string{"1", "2", "3"}, wantShows: 3, wantNotice: true},
		{name: "up next reaches an empty page at pages_limit", handler: SyncGetUpNextHandler{}, path: "/sync/progress/up_next",
			pagesLimit: 3, full: 2, wantPages: []string{"1", "2", "3"}, wantShows: 2},
		{name: "up next with an empty first page", handler: SyncGetUpNextHandler{}, path: "/sync/progress/up_next",
			full: 0, wantPages: []string{"1"}, wantShows: 0},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			s := setup(t)
			defer s.Teardown()

			pages := []string{}
			s.Mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				page := r.URL.Query().Get("page")
				pages = append(pages, page)
				// placeholder counts: every page claims to be the last one
				w.Header().Set(trakt.HeaderPaginationPage, page)
				w.Header().Set(trakt.HeaderPaginationPageCount, page)
				if n, err := strconv.Atoi(page); err == nil && n <= tt.full {
					test.SafeFprint(w, `[{"show":{"title":"Reacher"}}]`)
					return
				}
				test.SafeFprint(w, `[]`)
			})

			options := str.Options{Module: consts.Sync, PagesLimit: tt.pagesLimit, Output: filepath.Join(t.TempDir(), "out.json")}
			output := captureStdout(t, func() {
				test.AssertNilError(t, tt.handler.Handle(&options, s.Client))
			})
			test.AssertNoDiff(t, tt.wantPages, pages)
			notice := fmt.Sprintf(consts.PagesLimitMoreMsg, tt.pagesLimit)
			if got := strings.Contains(output, notice); got != tt.wantNotice {
				t.Errorf("pages_limit notice printed = %v, want %v", got, tt.wantNotice)
			}
			data, err := os.ReadFile(options.Output)
			test.AssertNilError(t, err)
			if got := strings.Count(string(data), `"title": "Reacher"`); got != tt.wantShows {
				t.Errorf("output holds %d shows, want %d", got, tt.wantShows)
			}
		})
	}
}
