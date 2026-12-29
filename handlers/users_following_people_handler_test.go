// Package handlers used to handle module actions
package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/test"
	"github.com/mfederowicz/trakt-sync/trakt"
	"github.com/stretchr/testify/assert"
)

func TestUsersFollowingPeopleHandlers(t *testing.T) {
	const person = `{"followed_at":"2026-12-28T20:06:06Z","person":{"name":"Bryan Cranston"}}`
	const movie = `{"type":"movie","movie":{"title":"Untitled"},"people":[{"person":{"name":"Bryan Cranston"},"roles":["acting"]}]}`
	const show = `{"type":"show","show":{"title":"New Show"},"people":[{"person":{"name":"Vince Gilligan"},"roles":["creating"]}]}`
	tests := []struct {
		name      string
		handler   Handler
		status    int
		pages     map[string]string // response body by page, "" when the request has no page
		limit     int
		wantCalls int
		wantJSON  string
		wantErr   string
	}{
		{name: "people", handler: UsersFollowingPeopleHandler{}, status: http.StatusOK, pages: map[string]string{"": "[" + person + "]"}, wantCalls: 1, wantJSON: "[" + person + "]"},
		{name: "people without vip", handler: UsersFollowingPeopleHandler{}, status: http.StatusForbidden, pages: map[string]string{"": `{"error":"vip_required"}`},
			wantCalls: 1, wantErr: "users -a following_people is for Trakt VIP users only"},
		{name: "people server error", handler: UsersFollowingPeopleHandler{}, status: http.StatusInternalServerError, wantCalls: 1, wantErr: "fetch followed people error"},
		{name: "titles all pages", handler: UsersFollowingPeopleTitlesHandler{}, status: http.StatusOK, pages: map[string]string{"1": "[" + movie + "]", "2": "[" + show + "]"},
			wantCalls: 2, wantJSON: "[" + movie + "," + show + "]"},
		{name: "titles pages limit", handler: UsersFollowingPeopleTitlesHandler{}, status: http.StatusOK, pages: map[string]string{"1": "[" + movie + "]"}, limit: 1,
			wantCalls: 1, wantJSON: "[" + movie + "]"},
		{name: "titles without vip", handler: UsersFollowingPeopleTitlesHandler{}, status: http.StatusForbidden, pages: map[string]string{"1": `{"error":"vip_required"}`},
			wantCalls: 1, wantErr: "users -a following_people_titles is for Trakt VIP users only"},
		{name: "titles server error", handler: UsersFollowingPeopleTitlesHandler{}, status: http.StatusInternalServerError, wantCalls: 1, wantErr: "fetch followed people titles error"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			s := setup(t)
			defer s.Teardown()
			calls := 0
			s.Mux.HandleFunc("/users/me/following/", func(w http.ResponseWriter, r *http.Request) {
				calls++
				test.AssertMethod(t, r, http.MethodGet)
				page := r.URL.Query().Get("page")
				if page != "" {
					w.Header().Set(trakt.HeaderPaginationPage, page)
					w.Header().Set(trakt.HeaderPaginationPageCount, "2")
				}
				w.WriteHeader(tt.status)
				test.SafeFprint(w, tt.pages[page])
			})

			output := filepath.Join(t.TempDir(), "out.json")
			err := tt.handler.Handle(&str.Options{Output: output, PagesLimit: tt.limit}, s.Client)
			assert.Equal(t, tt.wantCalls, calls)
			data, readErr := os.ReadFile(output)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error is %v, want it to contain %q", err, tt.wantErr)
				}
				assert.Error(t, readErr, "no export file")
				return
			}
			test.AssertNilError(t, err)
			test.AssertNilError(t, readErr)
			assert.JSONEq(t, tt.wantJSON, string(data))
		})
	}
}
