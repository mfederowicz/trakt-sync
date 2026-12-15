// Package handlers used to handle module actions
package handlers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/test"
	"github.com/mfederowicz/trakt-sync/trakt"
)

func TestMorePages(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageCount  string // empty: no pagination headers
		pagesLimit int
		want       bool
		wantOutput string
	}{
		{name: "next page within pages_limit", page: 1, pageCount: "7", pagesLimit: 2, want: true},
		{name: "pages_limit stops before the last page", page: 2, pageCount: "7", pagesLimit: 2, wantOutput: fmt.Sprintf(consts.PagesLimitReachedMsg, 2, "7")},
		{name: "last page", page: 2, pageCount: "2", pagesLimit: 2},
		{name: "no pagination headers", page: 1, pagesLimit: 2},
		{name: "no pages_limit", page: 5, pageCount: "7", pagesLimit: consts.PagesNoLimit, want: true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			resp := &str.Response{Response: &http.Response{Header: http.Header{}}}
			if tt.pageCount != consts.EmptyString {
				resp.Header.Set(trakt.HeaderPaginationPage, strconv.Itoa(tt.page))
				resp.Header.Set(trakt.HeaderPaginationPageCount, tt.pageCount)
			}
			options := &str.Options{PagesLimit: tt.pagesLimit}

			var got bool
			output := captureStdout(t, func() {
				got = MorePages(trakt.NewClient(nil), tt.page, resp, options)
			})
			if got != tt.want {
				t.Errorf("MorePages = %v, want %v", got, tt.want)
			}
			test.AssertNoDiff(t, tt.wantOutput, output)
		})
	}
}

// TestSyncGetRatingsPagesLimitNotice checks that an export cut by pages_limit says so.
func TestSyncGetRatingsPagesLimitNotice(t *testing.T) {
	s := setup(t)
	defer s.Teardown()

	pages := []string{}
	s.Mux.HandleFunc("/sync/ratings/movies", func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		w.Header().Set(trakt.HeaderPaginationPage, page)
		w.Header().Set(trakt.HeaderPaginationPageCount, "3")
		test.SafeFprint(w, `[{"rating":8,"type":"movie","movie":{"title":"Tron"}}]`)
	})

	options := str.Options{Module: consts.Sync, Action: consts.GetRatings, Type: "movies", PagesLimit: 2, Output: filepath.Join(t.TempDir(), "out.json")}
	output := captureStdout(t, func() {
		test.AssertNilError(t, SyncGetRatingsHandler{}.Handle(&options, s.Client))
	})
	test.AssertNoDiff(t, []string{"1", "2"}, pages)
	if want := fmt.Sprintf(consts.PagesLimitReachedMsg, 2, "3"); !strings.Contains(output, want) {
		t.Errorf("output %q lacks %q", output, want)
	}
}
