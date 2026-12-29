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
)

func TestPeopleFollowHandlers(t *testing.T) {
	const followed = `{"followed_at":"2026-12-28T20:06:06Z","person":{"name":"Bryan Cranston"}}`
	const notFound = "person bryan-cranston not found"
	tests := []struct {
		name     string
		handler  Handler
		id       string
		method   string
		status   int
		body     string
		wantFile bool
		wantErr  string
	}{
		{name: "follow", handler: PeopleFollowHandler{}, id: "bryan-cranston", method: http.MethodPost, status: http.StatusCreated, body: followed, wantFile: true},
		{name: "follow again", handler: PeopleFollowHandler{}, id: "bryan-cranston", method: http.MethodPost, status: http.StatusOK, body: followed, wantFile: true},
		{name: "follow without id", handler: PeopleFollowHandler{}, wantErr: consts.EmptyPersonIDMsg},
		{name: "follow without vip", handler: PeopleFollowHandler{}, id: "bryan-cranston", method: http.MethodPost, status: http.StatusForbidden,
			body: `{"error":"vip_required"}`, wantErr: "people -a follow is for Trakt VIP users only"},
		{name: "follow unknown person", handler: PeopleFollowHandler{}, id: "bryan-cranston", method: http.MethodPost, status: http.StatusNotFound,
			body: `{"error":"person_not_found"}`, wantErr: notFound},
		{name: "follow not followable", handler: PeopleFollowHandler{}, id: "bryan-cranston", method: http.MethodPost, status: http.StatusConflict,
			body: `{"error":"person_not_followable"}`, wantErr: "person bryan-cranston cannot be followed"},
		{name: "follow over the limit", handler: PeopleFollowHandler{}, id: "bryan-cranston", method: http.MethodPost, status: 420,
			body: `{"error":"followed_people_limit_reached"}`, wantErr: "you already follow the most people Trakt allows"},
		{name: "follow server error", handler: PeopleFollowHandler{}, id: "bryan-cranston", method: http.MethodPost, status: http.StatusInternalServerError, body: `{}`, wantErr: "follow error"},
		{name: "unfollow", handler: PeopleUnfollowHandler{}, id: "bryan-cranston", method: http.MethodDelete, status: http.StatusNoContent},
		{name: "unfollow without id", handler: PeopleUnfollowHandler{}, wantErr: consts.EmptyPersonIDMsg},
		{name: "unfollow unknown person", handler: PeopleUnfollowHandler{}, id: "bryan-cranston", method: http.MethodDelete, status: http.StatusNotFound,
			body: `{"error":"person_not_found"}`, wantErr: notFound},
		{name: "unfollow server error", handler: PeopleUnfollowHandler{}, id: "bryan-cranston", method: http.MethodDelete, status: http.StatusInternalServerError, body: `{}`, wantErr: "unfollow error"},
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

			output := filepath.Join(t.TempDir(), "out.json")
			err := tt.handler.Handle(&str.Options{ID: tt.id, Output: output}, s.Client)

			wantCalls := []string{}
			if tt.method != "" {
				wantCalls = append(wantCalls, tt.method+" /people/bryan-cranston/follow")
			}
			test.AssertNoDiff(t, wantCalls, calls)
			data, readErr := os.ReadFile(output)
			if tt.wantFile != (readErr == nil) {
				t.Errorf("export file read error is %v, want a file: %v", readErr, tt.wantFile)
			}
			if tt.wantFile && !strings.Contains(string(data), `"followed_at"`) {
				t.Errorf("export is %s, want followed_at in it", data)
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
