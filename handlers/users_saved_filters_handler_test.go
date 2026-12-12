// Package handlers used to handle module actions
package handlers

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/trakt"
)

// Trakt removed the saved filters route from its API contract on 2026-12-11 (the live API answered 410 since
// 2026-12-07); the handler gets the locked notice, sends no request and writes nothing.
func TestUsersSavedFiltersHandlerLocked(t *testing.T) {
	s := setup(t)
	defer s.Teardown()

	calls := 0
	s.Mux.HandleFunc("/users/saved_filters/movies", func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusGone)
	})

	options := str.Options{Action: consts.SavedFilters, Type: "movies", Output: filepath.Join(t.TempDir(), "out.json")}
	err := UsersSavedFiltersHandler{}.Handle(&options, s.Client)
	removed := new(trakt.EndpointRemovedError)
	if !errors.As(err, &removed) {
		t.Fatalf("error is %v, want *trakt.EndpointRemovedError", err)
	}
	const want = "fetch saved filters error:GET users/saved_filters/{section} is locked since 2026-12-11: " +
		"Trakt retired saved filters, the live API answers 410 saved_filters_retired; no request was sent"
	if err.Error() != want {
		t.Errorf("error is %q, want %q", err.Error(), want)
	}
	if calls != 0 {
		t.Errorf("API calls = %d, want 0", calls)
	}
	if _, statErr := os.Stat(options.Output); !os.IsNotExist(statErr) {
		t.Errorf("output file written on error: %v", statErr)
	}
}
