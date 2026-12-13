package trakt

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// SearchService  handles communication with the search related
// methods of the Trakt API.
type SearchService Service

// GetTextQueryResults Search all text fields that a media object contains
// (i.e. title, overview, etc). Results are ordered by the most relevant score.
// Specify the type of results by sending a single value or a comma delimited string for multiple types.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getSearchQuery
func (s *SearchService) GetTextQueryResults(ctx context.Context, searchType string, opts *uri.ListOptions) ([]*str.SearchListItem, *str.Response, error) {
	var url = fmt.Sprintf("search/%s", searchType)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch text search url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.SearchListItem{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch text search err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetIDLookupResults Lookup items by their Trakt, IMDB, TMDB, or TVDB ID.
// If you use the search url without a type it might return multiple items
// if the id_type is not globally unique. Specify the type of results by
// sending a single value or a comma delimited string for multiple types.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getSearchLookup
func (s *SearchService) GetIDLookupResults(ctx context.Context, formatType string, id string, opts *uri.ListOptions) ([]*str.SearchListItem, *str.Response, error) {
	var url = fmt.Sprintf("search/%s/%s", formatType, id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch id lookup search url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.SearchListItem{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch lookup search err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetExactTextQueryResults Search for exact movie or show matches for the query.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getSearchExact
func (s *SearchService) GetExactTextQueryResults(ctx context.Context, searchType string, opts *uri.ListOptions) ([]*str.SearchListItem, *str.Response, error) {
	var url = fmt.Sprintf("search/%s/exact", searchType)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.SearchListItem{}
	resp, err := s.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetTrendingSearches Get globally trending recent searches by type.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getSearchTrending
func (s *SearchService) GetTrendingSearches(ctx context.Context, searchType string, opts *uri.ListOptions) ([]*str.SearchTrendingItem, *str.Response, error) {
	var url = fmt.Sprintf("search/recent_by_id/global/%s", searchType)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.SearchTrendingItem{}
	resp, err := s.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// AddRecentSearch Add a recent search to the global search trends.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postSearchRecentAdd
func (s *SearchService) AddRecentSearch(ctx context.Context, search *str.RecentSearch) (*str.Response, error) {
	var url = "search/recent"
	req, err := s.client.NewRequest(http.MethodPost, url, search)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// RemoveRecentSearch Remove a recent search from the global search trends.
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API no longer serves it (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*SearchService) RemoveRecentSearch(_ context.Context, _ *str.RecentSearch) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodPost, "search/recent/remove")
}
