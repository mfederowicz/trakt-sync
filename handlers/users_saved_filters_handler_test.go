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

// Since 2026-12-07 the live API answers 410 with an empty body for every saved filters section; the handler says why and writes nothing.
func TestUsersSavedFiltersHandlerGone(t *testing.T) {
	s := setup(t)
	defer s.Teardown()

	calls := 0
	s.Mux.HandleFunc("/users/saved_filters/movies", func(w http.ResponseWriter, r *http.Request) {
		calls++
		test.AssertMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusGone)
	})

	options := str.Options{Action: consts.SavedFilters, Type: "movies", Output: filepath.Join(t.TempDir(), "out.json")}
	err := UsersSavedFiltersHandler{}.Handle(&options, s.Client)
	if err == nil || !strings.Contains(err.Error(), "saved_filters: Trakt answered 410; saved filters are retired on the live API") {
		t.Fatalf("error is %v, want the saved filters retired message", err)
	}
	if !strings.Contains(err.Error(), "410") {
		t.Errorf("error %v does not wrap the API error", err)
	}
	if calls != 1 {
		t.Errorf("API calls = %d, want 1", calls)
	}
	if _, statErr := os.Stat(options.Output); !os.IsNotExist(statErr) {
		t.Errorf("output file written on error: %v", statErr)
	}
}
