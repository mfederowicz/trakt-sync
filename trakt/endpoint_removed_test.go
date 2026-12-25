package trakt

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/mfederowicz/trakt-sync/deprecation"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// lockRegisteredRoutes makes every registered endpoint answer as locked until the test ends
func lockRegisteredRoutes(t *testing.T) {
	t.Helper()
	orig := lookupRoute
	lookupRoute = func(method, route string) (deprecation.Notice, bool) {
		notice, ok := orig(method, route)
		notice.Locked = "2026-11-01"
		return notice, ok
	}
	t.Cleanup(func() { lookupRoute = orig })
}

// TestLockedEndpointsSendNoRequest checks that every method of a registered endpoint, once the endpoint is
// locked or its code removed, returns an *EndpointRemovedError with its notice and never reaches the API.
func TestLockedEndpointsSendNoRequest(t *testing.T) {
	lockRegisteredRoutes(t)
	ctx := context.Background()
	tests := []struct {
		name    string
		method  string
		route   string
		reason  string // the reason of the 2026-10-13 routes still served when not set
		removed string // the Removed date of a route whose code is gone; it wins over the test's Locked date
		call    func(c *Client) (*str.Response, error)
	}{
		{name: "RefreshMovieMetadata", method: http.MethodPost, route: "movies/{id}/refresh", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				return c.Movies.RefreshMovieMetadata(ctx, "tron-legacy-2010")
			}},
		{name: "RefreshShowMetadata", method: http.MethodPost, route: "shows/{id}/refresh", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				return c.Shows.RefreshShowMetadata(ctx, "breaking-bad")
			}},
		{name: "RefreshPersonMetadata", method: http.MethodPost, route: "people/{id}/refresh", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				return c.People.RefreshPersonMetadata(ctx, "bryan-cranston")
			}},
		{name: "GetListsContainingThisPerson", method: http.MethodGet, route: "people/{id}/lists/{type}/{sort}",
			reason: "Trakt deprecated this endpoint: lists no longer hold people, so it always returns no lists", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.People.GetListsContainingThisPerson(ctx, "bryan-cranston", "personal", "popular", &uri.ListOptions{})
				return resp, err
			}},
		{name: "RemoveRecentSearch", method: http.MethodPost, route: "search/recent/remove", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				return c.Search.RemoveRecentSearch(ctx, &str.RecentSearch{Query: "reacher", ID: 139606, Type: "shows"})
			}},
		{name: "AddSavedFilters", method: http.MethodPost, route: "users/saved_filters", removed: "2026-12-07",
			reason: "Trakt retired saved filters, the live API answers 410 saved_filters_retired", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Users.AddSavedFilters(ctx, []*str.SavedFilterAdd{{Name: str.String("Sci-fi")}})
				return resp, err
			}},
		{name: "DeleteSavedFilter", method: http.MethodDelete, route: "users/saved_filters/{id}", removed: "2026-12-07",
			reason: "Trakt retired saved filters, the live API answers 410 saved_filters_retired", call: func(c *Client) (*str.Response, error) {
				return c.Users.DeleteSavedFilter(ctx, 101)
			}},
		{name: "GetSavedFilters", method: http.MethodGet, route: "users/saved_filters/{section}", removed: "2026-12-25",
			reason: "Trakt retired saved filters, the live API answers 410 saved_filters_retired", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Users.GetSavedFilters(ctx, "movies")
				return resp, err
			}},
		{name: "UpdateFavorites", method: http.MethodPut, route: "sync/favorites", call: func(c *Client) (*str.Response, error) {
			_, resp, err := c.Sync.UpdateFavorites(ctx, new(str.PersonalList))
			return resp, err
		}},
		{name: "GetSocialMovieRecommendations", method: http.MethodGet, route: "social_recommendations/movies", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.SocialRecommendations.GetSocialMovieRecommendations(ctx, &uri.ListOptions{})
				return resp, err
			}},
		{name: "GetHotMovies", method: http.MethodGet, route: "movies/hot", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Movies.GetHotMovies(ctx, &uri.ListOptions{})
				return resp, err
			}},
		{name: "GetStreamingMovies", method: http.MethodGet, route: "movies/streaming/{period}", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Movies.GetStreamingMovies(ctx, "daily", &uri.ListOptions{})
				return resp, err
			}},
		{name: "ConnectPlex", method: http.MethodPost, route: "users/settings/plex/connect", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Users.ConnectPlex(ctx, &str.PlexConnect{ReturnURL: str.String("trakt://settings")})
				return resp, err
			}},
		{name: "GetPlexServers", method: http.MethodGet, route: "users/settings/plex/servers", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Users.GetPlexServers(ctx)
				return resp, err
			}},
		{name: "GetPlexServerAccounts", method: http.MethodGet, route: "users/settings/plex/servers/{server_id}", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Users.GetPlexServerAccounts(ctx, "abc")
				return resp, err
			}},
		{name: "SyncPlex", method: http.MethodPost, route: "users/settings/plex/sync", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				return c.Users.SyncPlex(ctx, &str.PlexSyncRequest{ServerID: str.String("abc")})
			}},
		{name: "GetPlexSettings", method: http.MethodGet, route: "users/settings/plex", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.Users.GetPlexSettings(ctx)
				return resp, err
			}},
		{name: "UpdatePlexSettings", method: http.MethodPut, route: "users/settings/plex", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				return c.Users.UpdatePlexSettings(ctx, &str.PlexSettingsUpdate{TriggerSync: &str.PlexTriggerSync{WatchedAllData: str.Bool(true)}})
			}},
		{name: "DisconnectPlex", method: http.MethodDelete, route: "users/settings/plex/connect", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				return c.Users.DisconnectPlex(ctx)
			}},
		{name: "GetSocialShowRecommendations", method: http.MethodGet, route: "social_recommendations/shows", removed: "2026-12-07",
			reason: "Trakt removed this endpoint from its API, the live API no longer serves it", call: func(c *Client) (*str.Response, error) {
				_, resp, err := c.SocialRecommendations.GetSocialShowRecommendations(ctx, &uri.ListOptions{})
				return resp, err
			}},
	}
	if len(tests) != len(deprecation.Notices()) {
		t.Errorf("%d methods tested, %d notices registered", len(tests), len(deprecation.Notices()))
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			setup := Setup()
			defer setup.Teardown()
			var requests atomic.Int32
			setup.Mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusNotFound)
			})

			resp, err := tt.call(setup.Client)
			if resp != nil {
				t.Errorf("response is %v, want nil", resp)
			}
			removed := new(EndpointRemovedError)
			if !errors.As(err, &removed) {
				t.Fatalf("error is %v, want *EndpointRemovedError", err)
			}
			if removed.Notice.Method != tt.method || removed.Notice.Route != tt.route {
				t.Errorf("notice is for %s %s, want %s %s", removed.Notice.Method, removed.Notice.Route, tt.method, tt.route)
			}
			reason := "Trakt dropped this endpoint from its API contract, it may stop working"
			if tt.reason != "" {
				reason = tt.reason
			}
			stage := " is locked since 2026-11-01: "
			if tt.removed != "" {
				stage = " is removed since " + tt.removed + ": "
			}
			want := tt.method + " " + tt.route + stage + reason + "; no request was sent"
			if err.Error() != want {
				t.Errorf("error is %q, want %q", err.Error(), want)
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("%d requests sent, want 0", got)
			}
		})
	}
}

// TestLockedEndpointLeavesOthersAlone checks that routes sharing a path or prefix with a registered one still pass
// when the registered ones are locked, and that a registered route passes while it is only deprecated.
func TestLockedEndpointLeavesOthersAlone(t *testing.T) {
	if err := lockedEndpoint(http.MethodPut, "sync/favorites"); err != nil {
		t.Errorf("deprecated route is locked: %v", err)
	}
	lockRegisteredRoutes(t)
	if err := lockedEndpoint(http.MethodPut, "sync/favorites"); err == nil {
		t.Error("locked route passes")
	}
	for _, tt := range []struct{ method, route string }{
		{http.MethodPost, "sync/favorites"},
		{http.MethodGet, "users/hidden/{section}"},
		{http.MethodPost, "movies/{id}/refresh/justwatch"},
		{http.MethodPost, "search/recent"},
		{http.MethodGet, "users/settings"},
	} {
		if err := lockedEndpoint(tt.method, tt.route); err != nil {
			t.Errorf("%s %s: %v, want nil", tt.method, tt.route, err)
		}
	}
}

// TestRemovedEndpointNotRegistered checks that a removed method still fails when its route is missing from the
// registry, so it never reports success without a request.
func TestRemovedEndpointNotRegistered(t *testing.T) {
	err := removedEndpoint(http.MethodGet, "no/such/route")
	removed := new(EndpointRemovedError)
	if !errors.As(err, &removed) {
		t.Fatalf("error is %v, want *EndpointRemovedError", err)
	}
	if removed.Notice.Method != http.MethodGet || removed.Notice.Route != "no/such/route" {
		t.Errorf("notice is for %s %s, want GET no/such/route", removed.Notice.Method, removed.Notice.Route)
	}
}
