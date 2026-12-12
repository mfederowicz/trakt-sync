// Package handlers used to handle module actions
package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/test"
	"github.com/mfederowicz/trakt-sync/trakt"
	"github.com/stretchr/testify/assert"
)

func TestPeopleShowEpisodesHandler(t *testing.T) {
	const path = "/people/bryan-cranston/shows/breaking-bad/episodes"
	pages := map[string]string{
		"1": `[{"characters":["Walter White"],"jobs":{"directing":["Director"]},"episode":{"season":1,"number":1,"title":"Pilot"}}]`,
		"2": `[{"characters":[],"jobs":{"production":["Producer"]},"episode":{"season":5,"number":16,"title":"Felina"}}]`,
	}
	tests := []struct {
		name      string
		options   str.Options
		wantErr   string
		wantCalls int
		wantQuery string
		wantJSON  string
	}{
		{name: "all pages", options: str.Options{ID: "bryan-cranston", ShowID: "breaking-bad", ExtendedInfo: "full"}, wantCalls: 2, wantQuery: "extended=full&page=2",
			wantJSON: `[{"characters":["Walter White"],"jobs":{"directing":["Director"]},"episode":{"season":1,"number":1,"title":"Pilot"}},` +
				`{"characters":[],"jobs":{"production":["Producer"]},"episode":{"season":5,"number":16,"title":"Felina"}}]`},
		{name: "pages limit", options: str.Options{ID: "bryan-cranston", ShowID: "breaking-bad", PagesLimit: 1}, wantCalls: 1, wantQuery: "page=1",
			wantJSON: `[{"characters":["Walter White"],"jobs":{"directing":["Director"]},"episode":{"season":1,"number":1,"title":"Pilot"}}]`},
		{name: "without person", options: str.Options{ShowID: "breaking-bad"}, wantErr: consts.EmptyPersonIDMsg},
		{name: "without show", options: str.Options{ID: "bryan-cranston"}, wantErr: consts.EmptyPeopleShowIDMsg},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			s := setup(t)
			defer s.Teardown()

			calls := 0
			lastQuery := ""
			s.Mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
				calls++
				test.AssertMethod(t, r, http.MethodGet)
				lastQuery = r.URL.RawQuery
				page := r.URL.Query().Get("page")
				w.Header().Set(trakt.HeaderPaginationPage, page)
				w.Header().Set(trakt.HeaderPaginationPageCount, "2")
				test.SafeFprint(w, pages[page])
			})

			options := tt.options
			options.Module = consts.People
			options.Action = consts.ShowEpisodes
			options.Output = filepath.Join(t.TempDir(), "out.json")
			err := PeopleShowEpisodesHandler{}.Handle(&options, s.Client)
			if calls != tt.wantCalls {
				t.Errorf("API calls = %d, want %d", calls, tt.wantCalls)
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error is %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			test.AssertNilError(t, err)
			if lastQuery != tt.wantQuery {
				t.Errorf("last query = %q, want %q", lastQuery, tt.wantQuery)
			}
			got, err := os.ReadFile(options.Output)
			test.AssertNilError(t, err)
			assert.JSONEq(t, tt.wantJSON, string(got))
		})
	}
}
