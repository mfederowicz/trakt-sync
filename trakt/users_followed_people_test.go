// Package trakt is a Go client for the Trakt API
package trakt

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mfederowicz/trakt-sync/test"
	"github.com/mfederowicz/trakt-sync/uri"
	"github.com/stretchr/testify/assert"
)

func TestUsersServiceFollowedPeople(t *testing.T) {
	const people = `[{"followed_at":"2026-12-28T20:06:06Z","person":{"name":"Bryan Cranston","ids":{"trakt":1}}}]`
	const titles = `[{"type":"movie","movie":{"title":"Untitled","year":2027},"people":[{"person":{"name":"Bryan Cranston"},"roles":["acting","directing"]}]},` +
		`{"type":"show","show":{"title":"New Show"},"people":[{"person":{"name":"Vince Gilligan"},"roles":["creating"]}]}]`
	tests := []struct {
		name  string
		path  string
		query string
		body  string
		call  func(c *Client) (any, error)
	}{
		{name: "people", path: "/users/me/following/people", body: people, call: func(c *Client) (any, error) {
			list, _, err := c.Users.GetFollowedPeople(context.Background())
			return list, err
		}},
		{name: "titles", path: "/users/me/following/people/titles", query: "limit=10&page=2", body: titles, call: func(c *Client) (any, error) {
			list, _, err := c.Users.GetFollowedPeopleTitles(context.Background(), &uri.ListOptions{Page: 2, Limit: 10})
			return list, err
		}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			setup := Setup()
			defer setup.Teardown()
			setup.Mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				test.AssertMethod(t, r, http.MethodGet)
				assert.Equal(t, tt.query, r.URL.RawQuery)
				test.SafeFprint(w, tt.body)
			})

			got, err := tt.call(setup.Client)
			test.AssertNilError(t, err)
			out, err := json.Marshal(got)
			test.AssertNilError(t, err)
			assert.JSONEq(t, tt.body, string(out))
		})
	}
}
