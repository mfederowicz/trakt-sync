// Package cmds used for commands modules
package cmds

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/mfederowicz/trakt-sync/cfg"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/trakt/trakttest"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

// TestRecommendationsPeopleRoutes checks the people routes behind -a people, -hide and -unhide,
// and that -unhide sends nothing for movies and shows, which have no such route.
func TestRecommendationsPeopleRoutes(t *testing.T) {
	fs := afero.NewMemMapFs()
	assert.NoError(t, fs.MkdirAll("/rec-people/", consts.X755))
	assert.NoError(t, afero.WriteFile(fs, "/rec-people/token.json", []byte("{}"), consts.X644))
	assert.NoError(t, afero.WriteFile(fs, "/rec-people/user_settings.json", []byte("{}"), consts.X644))
	config := cfg.DefaultConfig()
	config.ClientID, config.ClientSecret = "a", "b"
	config.TokenPath, config.SettingsPath = "/rec-people/token.json", "/rec-people/user_settings.json"

	tests := []struct {
		name    string
		args    []string
		want    []string
		wantErr string
	}{
		{name: "list", args: []string{"-a", "people"}, want: []string{"GET /recommendations/people"}},
		{name: "hide", args: []string{"-a", "people", "-hide", "-i", "john-wayne"}, want: []string{"POST /recommendations/people/john-wayne/hide"}},
		{name: "unhide", args: []string{"-a", "people", "-unhide", "-i", "john-wayne"}, want: []string{"DELETE /recommendations/people/john-wayne/hide"}},
		{name: "movies unhide", args: []string{"-a", "movies", "-unhide", "-i", "tron-legacy-2010"}, wantErr: consts.UnhideOnlyPeopleMsg},
		{name: "shows unhide", args: []string{"-a", "shows", "-unhide", "-i", "the-sopranos"}, wantErr: consts.UnhideOnlyPeopleMsg},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			resetAllFlags()
			t.Cleanup(resetAllFlags)
			setup := trakttest.Setup()
			defer setup.Teardown()
			var got []string
			setup.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				got = append(got, r.Method+" "+r.URL.Path)
				_, _ = w.Write([]byte(`{}`))
			})

			args := append([]string{"-o", filepath.Join(t.TempDir(), "out.json")}, tt.args...)
			err := RecommendationsCmd.Exec(fs, setup.Client, config, args)
			assert.Equal(t, tt.want, got)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
