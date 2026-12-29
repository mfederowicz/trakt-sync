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
	"github.com/stretchr/testify/assert"
)

func TestRecommendationsPeopleHandler(t *testing.T) {
	const people = `{"source":"popular","people":[{"person":{"name":"Bryan Cranston"},"role":"acting","watched_count":0,` +
		`"titles":[{"type":"show","show":{"title":"Breaking Bad"}},{"type":"movie","movie":{"title":"Trumbo"}}]}]}`
	const list = "GET /recommendations/people"
	const hide = "POST /recommendations/people/bryan-cranston/hide"
	const unhide = "DELETE /recommendations/people/bryan-cranston/hide"
	const vip = `{"error":"vip_required"}`
	tests := []struct {
		name     string
		options  str.Options
		status   int
		body     string
		wantCall string
		wantJSON string
		wantErr  string
	}{
		{name: "list", status: http.StatusOK, body: people, wantCall: list, wantJSON: people},
		{name: "empty list", status: http.StatusOK, body: `{"source":"taste","people":[]}`, wantCall: list, wantJSON: `{"source":"taste","people":[]}`},
		{name: "list without vip", status: http.StatusForbidden, body: vip, wantCall: list, wantErr: "recommendations -a people is for Trakt VIP users only"},
		{name: "list server error", status: http.StatusInternalServerError, wantCall: list, wantErr: "fetch people recommendations error"},
		{name: "hide", options: str.Options{Hide: true, InternalID: "bryan-cranston"}, status: http.StatusNoContent, wantCall: hide},
		{name: "hide without vip", options: str.Options{Hide: true, InternalID: "bryan-cranston"}, status: http.StatusForbidden, body: vip, wantCall: hide,
			wantErr: "recommendations -a people -hide is for Trakt VIP users only"},
		{name: "hide unknown person", options: str.Options{Hide: true, InternalID: "bryan-cranston"}, status: http.StatusNotFound, body: `{"error":"person_not_found"}`,
			wantCall: hide, wantErr: "person bryan-cranston not found"},
		{name: "hide server error", options: str.Options{Hide: true, InternalID: "bryan-cranston"}, status: http.StatusInternalServerError, wantCall: hide, wantErr: "hide recommendation error"},
		{name: "hide without id", options: str.Options{Hide: true}, wantErr: consts.EmptyPersonIDMsg},
		{name: "unhide", options: str.Options{Unhide: true, InternalID: "bryan-cranston"}, status: http.StatusNoContent, wantCall: unhide},
		{name: "unhide without vip", options: str.Options{Unhide: true, InternalID: "bryan-cranston"}, status: http.StatusForbidden, body: vip, wantCall: unhide,
			wantErr: "recommendations -a people -unhide is for Trakt VIP users only"},
		{name: "unhide without id", options: str.Options{Unhide: true}, wantErr: consts.EmptyPersonIDMsg},
		{name: "hide and unhide", options: str.Options{Hide: true, Unhide: true, InternalID: "bryan-cranston"}, wantErr: consts.HideUnhideConflictMsg},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			s := setup(t)
			defer s.Teardown()
			calls := []string{}
			s.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				calls = append(calls, r.Method+" "+r.URL.Path)
				w.WriteHeader(tt.status)
				test.SafeFprint(w, tt.body)
			})

			options := tt.options
			options.Action = consts.People
			options.Output = filepath.Join(t.TempDir(), "out.json")
			err := RecommendationsPeopleHandler{}.Handle(&options, s.Client)

			wantCalls := []string{}
			if tt.wantCall != "" {
				wantCalls = append(wantCalls, tt.wantCall)
			}
			assert.Equal(t, wantCalls, calls)
			data, readErr := os.ReadFile(options.Output)
			if tt.wantJSON == "" {
				assert.Error(t, readErr, "no export file")
			} else {
				assert.JSONEq(t, tt.wantJSON, string(data))
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error is %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			test.AssertNilError(t, err)
		})
	}
}
