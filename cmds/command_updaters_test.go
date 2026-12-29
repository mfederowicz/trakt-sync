// Package cmds used for commands modules
package cmds

import (
	"flag"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mfederowicz/trakt-sync/cfg"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/handlers"
	"github.com/mfederowicz/trakt-sync/trakt/trakttest"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

// resetAllFlags restores every flag default; flag values are package globals shared by all Exec calls.
// Each command also gets a fresh FlagSet with the same flag values, so flagIsSet forgets flags parsed by earlier subtests.
func resetAllFlags() {
	reset := func(f *flag.Flag) {
		if !strings.HasPrefix(f.Name, "test.") { // leave go test's own flags alone
			_ = f.Value.Set(f.DefValue)
		}
	}
	flag.VisitAll(reset)
	for _, c := range Commands {
		fresh := flag.NewFlagSet(c.Name, flag.ContinueOnError)
		c.Flag.VisitAll(func(f *flag.Flag) {
			reset(f)
			fresh.Var(f.Value, f.Name, f.Usage)
		})
		c.Flag = *fresh
	}
}

// TestModuleFlagUpdaters checks that each command's -period / -start_date reach its own request
// and that date defaults keep the last consts.DefaultStartAtDays window.
func TestModuleFlagUpdaters(t *testing.T) {
	fs := afero.NewMemMapFs()
	assert.NoError(t, fs.MkdirAll("/upd/", consts.X755))
	assert.NoError(t, afero.WriteFile(fs, "/upd/token.json", []byte("{}"), consts.X644))
	assert.NoError(t, afero.WriteFile(fs, "/upd/user_settings.json", []byte(`{"user":{"username":"sean"}}`), consts.X644))
	config := cfg.DefaultConfig()
	config.ClientID, config.ClientSecret = "a", "b"
	config.TokenPath, config.SettingsPath = "/upd/token.json", "/upd/user_settings.json"

	// ConvertDateString gives a date-only -start_date the current full hour, so compute it the same way
	startDate := func(tz string) string {
		common := handlers.CommonLogic{}
		return common.ConvertDateString("2026-01-15", consts.DefaultStartDateFormat, tz, true)
	}
	window := func(tz string) string {
		common := handlers.CommonLogic{}
		return common.DateLastDays(consts.DefaultStartAtDays, tz, true)
	}
	tests := []struct {
		name string
		cmd  *Command
		args []string
		path func(tz string) string
	}{
		{name: "movies -period", cmd: MoviesCmd, args: []string{"-a", "favorited", "-period", "daily"}, path: func(string) string { return "/movies/favorited/daily" }},
		{name: "movies default period", cmd: MoviesCmd, args: []string{"-a", "favorited"}, path: func(string) string { return "/movies/favorited/" + cfg.DefaultConfig().MoviesPeriod }},
		{name: "movies -start_date", cmd: MoviesCmd, args: []string{"-a", "updates", "-start_date", "2026-01-15"}, path: func(tz string) string { return "/movies/updates/" + startDate(tz) }},
		{name: "movies default start", cmd: MoviesCmd, args: []string{"-a", "updates"}, path: func(tz string) string { return "/movies/updates/" + window(tz) }},
		{name: "movies streaming is locked", cmd: MoviesCmd, args: []string{"-a", "streaming", "-period", "daily"}, path: func(string) string { return "" }},
		{name: "movies streaming -period all is rejected", cmd: MoviesCmd, args: []string{"-a", "streaming", "-period", "all"}, path: func(string) string { return "" }},
		{name: "movies report", cmd: MoviesCmd, args: []string{"-a", "report", "-i", "tron-legacy-2010", "-r", "spam"}, path: func(string) string { return "/movies/tron-legacy-2010/report" }},
		{name: "movies report default reason is rejected", cmd: MoviesCmd, args: []string{"-a", "report", "-i", "tron-legacy-2010"}, path: func(string) string { return "" }},
		{name: "movies refresh_justwatch", cmd: MoviesCmd, args: []string{"-a", "refresh_justwatch", "-i", "tron-legacy-2010"}, path: func(string) string { return "/movies/tron-legacy-2010/refresh/justwatch" }},
		{name: "movies sentiments", cmd: MoviesCmd, args: []string{"-a", "sentiments", "-i", "tron-legacy-2010"}, path: func(string) string { return "/movies/tron-legacy-2010/sentiments" }},
		{name: "movies watchnow", cmd: MoviesCmd, args: []string{"-a", "watchnow", "-i", "tron-legacy-2010", "-country", "us"}, path: func(string) string { return "/movies/tron-legacy-2010/watchnow/us" }},
		{name: "movies watchnow default country is rejected", cmd: MoviesCmd, args: []string{"-a", "watchnow", "-i", "tron-legacy-2010"}, path: func(string) string { return "" }},
		{name: "movies justwatch_links", cmd: MoviesCmd, args: []string{"-a", "justwatch_links", "-i", "tron-legacy-2010", "-country", "pl"}, path: func(string) string { return "/movies/tron-legacy-2010/watchnow/justwatch_links/pl" }},
		{name: "shows report", cmd: ShowsCmd, args: []string{"-a", "report", "-i", "the-sopranos", "-r", "metadata", "-message", "wrong overview"}, path: func(string) string { return "/shows/the-sopranos/report" }},
		{name: "shows report default reason is rejected", cmd: ShowsCmd, args: []string{"-a", "report", "-i", "the-sopranos"}, path: func(string) string { return "" }},
		{name: "shows sentiments", cmd: ShowsCmd, args: []string{"-a", "sentiments", "-i", "the-sopranos"}, path: func(string) string { return "/shows/the-sopranos/sentiments" }},
		{name: "shows watchnow", cmd: ShowsCmd, args: []string{"-a", "watchnow", "-i", "the-sopranos", "-country", "us"}, path: func(string) string { return "/shows/the-sopranos/watchnow/us" }},
		{name: "shows watchnow default country is rejected", cmd: ShowsCmd, args: []string{"-a", "watchnow", "-i", "the-sopranos"}, path: func(string) string { return "" }},
		{name: "shows justwatch_links", cmd: ShowsCmd, args: []string{"-a", "justwatch_links", "-i", "the-sopranos", "-country", "pl"}, path: func(string) string { return "/shows/the-sopranos/watchnow/justwatch_links/pl" }},
		{name: "seasons report", cmd: SeasonsCmd, args: []string{"-a", "report", "-i", "the-sopranos", "-season", "1", "-r", "metadata"}, path: func(string) string { return "/shows/the-sopranos/seasons/1/report" }},
		{name: "seasons report specials", cmd: SeasonsCmd, args: []string{"-a", "report", "-i", "the-sopranos", "-season", "0", "-r", "metadata"}, path: func(string) string { return "/shows/the-sopranos/seasons/0/report" }},
		{name: "seasons report by trakt id (-i without -season)", cmd: SeasonsCmd, args: []string{"-a", "report", "-i", "3950", "-r", "metadata"}, path: func(string) string { return "/seasons/3950/report" }},
		{name: "episodes report", cmd: EpisodesCmd, args: []string{"-a", "report", "-i", "the-sopranos", "-season", "1", "-episode", "2", "-r", "runtime"}, path: func(string) string { return "/shows/the-sopranos/seasons/1/episodes/2/report" }},
		{name: "episodes report by trakt id (-i without -season/-episode)", cmd: EpisodesCmd, args: []string{"-a", "report", "-i", "73482", "-r", "runtime"}, path: func(string) string { return "/episodes/73482/report" }},
		{name: "episodes report with only -episode is rejected", cmd: EpisodesCmd, args: []string{"-a", "report", "-i", "the-sopranos", "-episode", "2", "-r", "runtime"}, path: func(string) string { return "" }},
		{name: "episodes report with only -season is rejected", cmd: EpisodesCmd, args: []string{"-a", "report", "-i", "the-sopranos", "-season", "1", "-r", "runtime"}, path: func(string) string { return "" }},
		{name: "episodes watchnow", cmd: EpisodesCmd, args: []string{"-a", "watchnow", "-i", "the-sopranos", "-season", "1", "-episode", "2", "-country", "us"}, path: func(string) string { return "/shows/the-sopranos/seasons/1/episodes/2/watchnow/us" }},
		{name: "episodes watchnow by trakt id (-i without -season/-episode)", cmd: EpisodesCmd, args: []string{"-a", "watchnow", "-i", "73482", "-country", "us"}, path: func(string) string { return "/episodes/73482/watchnow/us" }},
		{name: "episodes watchnow with only -season is rejected", cmd: EpisodesCmd, args: []string{"-a", "watchnow", "-i", "the-sopranos", "-season", "1", "-country", "us"}, path: func(string) string { return "" }},
		{name: "episodes watchnow default country is rejected", cmd: EpisodesCmd, args: []string{"-a", "watchnow", "-i", "the-sopranos", "-season", "1", "-episode", "2"}, path: func(string) string { return "" }},
		{name: "seasons justwatch_links", cmd: SeasonsCmd, args: []string{"-a", "justwatch_links", "-i", "the-sopranos", "-season", "1", "-country", "pl"}, path: func(string) string { return "/shows/the-sopranos/seasons/1/watchnow/justwatch_links/pl" }},
		{name: "shows refresh_justwatch", cmd: ShowsCmd, args: []string{"-a", "refresh_justwatch", "-i", "the-sopranos"}, path: func(string) string { return "/shows/the-sopranos/refresh/justwatch" }},
		{name: "shows -period", cmd: ShowsCmd, args: []string{"-a", "favorited", "-period", "daily"}, path: func(string) string { return "/shows/favorited/daily" }},
		{name: "shows -start_date", cmd: ShowsCmd, args: []string{"-a", "updates", "-start_date", "2026-01-15"}, path: func(tz string) string { return "/shows/updates/" + startDate(tz) }},
		{name: "shows default start", cmd: ShowsCmd, args: []string{"-a", "updates"}, path: func(tz string) string { return "/shows/updates/" + window(tz) }},
		{name: "people report", cmd: PeopleCmd, args: []string{"-a", "report", "-i", "john-wayne", "-r", "metadata", "-message", "wrong birthday"}, path: func(string) string { return "/people/john-wayne/report" }},
		{name: "people report default reason is rejected", cmd: PeopleCmd, args: []string{"-a", "report", "-i", "john-wayne"}, path: func(string) string { return "" }},
		{name: "people follow", cmd: PeopleCmd, args: []string{"-a", "follow", "-i", "john-wayne"}, path: func(string) string { return "/people/john-wayne/follow" }},
		{name: "people unfollow", cmd: PeopleCmd, args: []string{"-a", "unfollow", "-i", "john-wayne"}, path: func(string) string { return "/people/john-wayne/follow" }},
		{name: "people follow without -i is rejected", cmd: PeopleCmd, args: []string{"-a", "follow"}, path: func(string) string { return "" }},
		{name: "people -start_date", cmd: PeopleCmd, args: []string{"-a", "updates", "-start_date", "2026-01-15"}, path: func(tz string) string { return "/people/updates/" + startDate(tz) }},
		{name: "people show_episodes", cmd: PeopleCmd, args: []string{"-a", "show_episodes", "-i", "john-wayne", "-show", "gunsmoke"}, path: func(string) string { return "/people/john-wayne/shows/gunsmoke/episodes" }},
		{name: "people show_episodes without -show is rejected", cmd: PeopleCmd, args: []string{"-a", "show_episodes", "-i", "john-wayne"}, path: func(string) string { return "" }},
		{name: "people lists", cmd: PeopleCmd, args: []string{"-a", "lists", "-i", "john-wayne"}, path: func(string) string { return "/people/john-wayne/lists/personal/popular" }},
		{name: "people lists -t -s", cmd: PeopleCmd, args: []string{"-a", "lists", "-i", "john-wayne", "-t", "official", "-s", "likes"}, path: func(string) string { return "/people/john-wayne/lists/official/likes" }},
		{name: "people default start", cmd: PeopleCmd, args: []string{"-a", "updates"}, path: func(tz string) string { return "/people/updates/" + window(tz) }},
		{name: "calendars -start_date", cmd: CalendarsCmd, args: []string{"-a", "all_shows", "-start_date", "2026-01-15", "-days", "3"}, path: func(string) string { return "/calendars/all/shows/2026-01-15/3" }},
		{name: "calendars default", cmd: CalendarsCmd, args: []string{"-a", "all_shows"}, path: func(string) string { return "/calendars/all/shows/" + time.Now().Format("2006-01-02") + "/7" }},
		{name: "calendars legacy action name", cmd: CalendarsCmd, args: []string{"-a", "all-shows"}, path: func(string) string { return "/calendars/all/shows/" + time.Now().Format("2006-01-02") + "/7" }},
		{name: "sync default window", cmd: SyncCmd, args: []string{"-a", "get_history", "-t", "movies"}, path: func(string) string { return "/sync/history/movies" }},
		{name: "users history default window", cmd: UsersCmd, args: []string{"-a", "history", "-u", "sean"}, path: func(string) string { return "/users/sean/history/movies" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetAllFlags()
			t.Cleanup(resetAllFlags)

			setup := trakttest.Setup()
			defer setup.Teardown()
			var gotPath, gotStartAt string
			setup.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotStartAt = r.URL.Path, r.URL.Query().Get("start_at")
				_, _ = w.Write([]byte(`[]`))
			})

			// -o keeps handler output files out of the working tree
			args := append([]string{"-o", filepath.Join(t.TempDir(), "out.json")}, tt.args...)
			_ = tt.cmd.Exec(fs, setup.Client, config, args)
			tz := tt.cmd.Options.Timezone
			assert.Equal(t, tt.path(tz), gotPath)
			if tt.cmd == SyncCmd || tt.cmd == UsersCmd {
				// history keeps its bounded default window instead of the whole history
				assert.Equal(t, window(tz), gotStartAt)
			}
		})
	}
}

// TestOutputFlag checks that -o sets the output file for modules whose updaters build their own file name.
func TestOutputFlag(t *testing.T) {
	fs := afero.NewMemMapFs()
	assert.NoError(t, fs.MkdirAll("/out/", consts.X755))
	assert.NoError(t, afero.WriteFile(fs, "/out/token.json", []byte("{}"), consts.X644))
	assert.NoError(t, afero.WriteFile(fs, "/out/user_settings.json", []byte(`{"user":{"username":"sean"}}`), consts.X644))
	config := cfg.DefaultConfig()
	config.ClientID, config.ClientSecret = "a", "b"
	config.TokenPath, config.SettingsPath = "/out/token.json", "/out/user_settings.json"

	tests := []struct {
		name string
		cmd  *Command
		args []string
	}{
		{name: "sync", cmd: SyncCmd, args: []string{"-a", "get_history", "-t", "movies"}},
		{name: "users", cmd: UsersCmd, args: []string{"-a", "history", "-u", "sean"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetAllFlags()
			t.Cleanup(resetAllFlags)

			setup := trakttest.Setup()
			defer setup.Teardown()
			setup.Mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`[]`))
			})

			output := filepath.Join(t.TempDir(), "out.json")
			_ = tt.cmd.Exec(fs, setup.Client, config, append([]string{"-o", output}, tt.args...))
			assert.Equal(t, output, tt.cmd.Options.Output)
		})
	}
}
