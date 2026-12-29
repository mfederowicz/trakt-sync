package str

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// UserLastActivities keeps every field of the contract's last activities response when decoded and encoded again.
func TestUserLastActivitiesKeepsContractFields(t *testing.T) {
	sections := []struct {
		name   string
		fields []string
	}{
		{name: "movies", fields: []string{"watched_at", "collected_at", "rated_at", "watchlisted_at", "favorited_at", "commented_at", "paused_at", "hidden_at"}},
		{name: "episodes", fields: []string{"watched_at", "collected_at", "rated_at", "watchlisted_at", "commented_at", "paused_at"}},
		{name: "shows", fields: []string{"rated_at", "watchlisted_at", "favorited_at", "commented_at", "hidden_at", "dropped_at"}},
		{name: "seasons", fields: []string{"rated_at", "watchlisted_at", "commented_at", "hidden_at"}},
		{name: "comments", fields: []string{"liked_at", "reacted_at", "blocked_at"}},
		{name: "lists", fields: []string{"liked_at", "reacted_at", "updated_at", "commented_at"}},
		{name: "people", fields: []string{"followed_at", "hidden_at"}},
		{name: "watchlist", fields: []string{"updated_at"}},
		{name: "favorites", fields: []string{"updated_at"}},
		{name: "collaborations", fields: []string{"updated_at"}},
		{name: "account", fields: []string{"settings_at", "followed_at", "following_at", "pending_at", "requested_at"}},
		{name: "saved_filters", fields: []string{"updated_at"}},
		{name: "notes", fields: []string{"updated_at"}},
	}
	for _, tt := range sections {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			fields := []string{}
			for i, field := range tt.fields {
				fields = append(fields, fmt.Sprintf(`"%s":"2026-12-%02dT20:06:06Z"`, field, i+1))
			}
			in := fmt.Sprintf(`{"all":"2026-12-28T20:06:06Z","%s":{%s}}`, tt.name, strings.Join(fields, ","))

			got := &UserLastActivities{}
			assert.NoError(t, json.Unmarshal([]byte(in), got))
			out, err := json.Marshal(got)
			assert.NoError(t, err)
			assert.JSONEq(t, in, string(out))
		})
	}
}
