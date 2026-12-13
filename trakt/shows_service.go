package trakt

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// ShowsService  handles communication with the shows related
// methods of the Trakt API.
type ShowsService Service

// GetShow Returns episode object.
func (s *ShowsService) GetShow(ctx context.Context, id string, opts *uri.ListOptions) (*str.Show, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s", id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch show url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)

	if err != nil {
		return nil, nil, err
	}

	result := new(str.Show)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		err = fmt.Errorf("show not found with traktId:%s", id)
	}

	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSingleEpisodeForShow Returns a single episode's details.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeSummary
func (s *ShowsService) GetSingleEpisodeForShow(ctx context.Context, id string, season int, episode int, opts *uri.ListOptions) (*str.Episode, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d", id, season, episode)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch single episode url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.Episode)
	resp, err := s.client.Do(ctx, req, &result)

	if err != nil {
		s.client.debug("fetch episode err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetTrendingShows Returns the most watched shows over the last 24 hours.
// Shows with the most watchers are returned first.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsTrending
func (s *ShowsService) GetTrendingShows(ctx context.Context, opts *uri.ListOptions) ([]*str.ShowsItem, *str.Response, error) {
	var url = "shows/trending"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch shows url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ShowsItem{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch shows err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetPopularShows Returns the most popular shows.
// Popularity is calculated using the rating percentage and the number of ratings.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsPopular
func (s *ShowsService) GetPopularShows(ctx context.Context, opts *uri.ListOptions) ([]*str.Show, *str.Response, error) {
	var url = "shows/popular"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch shows url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Show{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch shows err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetFavoritedShows Returns the most favorited shows in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsFavorited
func (s *ShowsService) GetFavoritedShows(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.ShowsItem, *str.Response, error) {
	var url = fmt.Sprintf("shows/favorited/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch shows url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ShowsItem{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch shows err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetPlayedShows Returns the most played (a single user can watch multiple episode multiple times) shows in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsPlayed
func (s *ShowsService) GetPlayedShows(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.ShowsItem, *str.Response, error) {
	var url = fmt.Sprintf("shows/played/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch shows url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	list := []*str.ShowsItem{}
	resp, err := s.client.Do(ctx, req, &list)
	if err != nil {
		s.client.debug("fetch shows err:" + err.Error())
		return nil, resp, err
	}
	return list, resp, nil
}

// GetWatchedShows  Returns the most watched (unique users) shows in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsWatched
func (s *ShowsService) GetWatchedShows(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.ShowsItem, *str.Response, error) {
	var url = fmt.Sprintf("shows/watched/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch shows url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ShowsItem{}
	resp, err := s.client.Do(ctx, req, &list)
	if err != nil {
		s.client.debug("fetch shows err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetCollectedShows Returns the most collected (unique users) shows in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsCollected
func (s *ShowsService) GetCollectedShows(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.ShowsItem, *str.Response, error) {
	var url = fmt.Sprintf("shows/collected/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch shows url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ShowsItem{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch shows err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAnticipatedShows Returns the most anticipated shows based on the number of lists a show appears on.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsAnticipated
func (s *ShowsService) GetAnticipatedShows(ctx context.Context, opts *uri.ListOptions) ([]*str.ShowsItem, *str.Response, error) {
	var url = "shows/anticipated"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch shows url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ShowsItem{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch shows err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAnticipatedRecommendations Returns unreleased shows ranked for the taste of the user, at most 100 in total.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsAnticipatedRecommendations
func (s *ShowsService) GetAnticipatedRecommendations(ctx context.Context, opts *uri.ListOptions) ([]*str.AnticipatedRecommendation, *str.Response, error) {
	var url = "shows/recommendations/anticipated"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.AnticipatedRecommendation{}
	resp, err := s.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetRecentlyUpdatedShows Returns all shows updated since the specified UTC date and time.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsUpdates
func (s *ShowsService) GetRecentlyUpdatedShows(ctx context.Context, startDate string, opts *uri.ListOptions) ([]*str.ShowsItem, *str.Response, error) {
	var url string

	url = fmt.Sprintf("shows/updates/%s", startDate)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch updates url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ShowsItem{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch updates err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetRecentlyUpdatedShowsTraktIDs Returns all show Trakt IDs updated since the specified UTC date and time.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsUpdatedIds
func (s *ShowsService) GetRecentlyUpdatedShowsTraktIDs(ctx context.Context, startDate string, opts *uri.ListOptions) ([]*int, *str.Response, error) {
	var url string

	url = fmt.Sprintf("shows/updates/id/%s", startDate)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch updates url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*int{}
	resp, err := s.client.Do(ctx, req, &list)

	if err != nil {
		s.client.debug("fetch updates err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllShowAliases Returns all title aliases for a show. Includes country where name is different.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsAliases
func (s *ShowsService) GetAllShowAliases(ctx context.Context, id string) ([]*str.Alias, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/aliases", id)
	s.client.debug("fetch aliases url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Alias{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found aliases for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch aliases err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllShowCertifications Returns all content certifications for a show, including the country.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsCertifications
func (s *ShowsService) GetAllShowCertifications(ctx context.Context, id string) ([]*str.Certification, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/certifications", id)
	s.client.debug("fetch certifications url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Certification{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found certifications for id/slug:%s", id)
	}

	if resp != nil && resp.StatusCode == http.StatusInternalServerError {
		return nil, nil, fmt.Errorf("fetch certifications: internal server error for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch certifications err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllShowTranslations Returns all translations for a show, including language and translated values for title, tagline and overview.
// An empty language returns all languages.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsTranslations
func (s *ShowsService) GetAllShowTranslations(ctx context.Context, id string, language string) ([]*str.Translation, *str.Response, error) {
	var url string
	if language != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/translations/%s", id, language)
	} else {
		url = fmt.Sprintf("shows/%s/translations", id)
	}

	s.client.debug("fetch translations url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Translation{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found translations for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch translations err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllEpisodeTranslations Returns all translations for an episode, including language and translated values for title, tagline and overview.
// An empty language returns all languages.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeTranslations
func (s *ShowsService) GetAllEpisodeTranslations(ctx context.Context, id string, season int, episode int, language string) ([]*str.Translation, *str.Response, error) {
	var url string
	if language != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/translations/%s", id, season, episode, language)
	} else {
		url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/translations", id, season, episode)
	}

	s.client.debug("fetch translations url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Translation{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found translations for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch translations err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllShowComments Returns all top level comments for a show.
// By default, the newest comments are returned first.
// Other sorting options include oldest, most likes, most replies, highest rated, lowest rated, and most plays..
// An empty sort uses the API default.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsComments
func (s *ShowsService) GetAllShowComments(ctx context.Context, id string, sort string, opts *uri.ListOptions) ([]*str.Comment, *str.Response, error) {
	var url string
	if sort != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/comments/%s", id, sort)
	} else {
		url = fmt.Sprintf("shows/%s/comments", id)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch comments url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Comment{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found comments for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch comments err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllEpisodeComments Returns all top level comments for an episode.
// By default, the newest comments are returned first.
// Other sorting options include oldest, most likes, most replies, highest rated, lowest rated, and most plays..
// An empty sort uses the API default.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeComments
func (s *ShowsService) GetAllEpisodeComments(ctx context.Context, id string, season int, episode int, sort string, opts *uri.ListOptions) ([]*str.Comment, *str.Response, error) {
	var url string
	if sort != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/comments/%s", id, season, episode, sort)
	} else {
		url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/comments", id, season, episode)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch comments url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Comment{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found comments for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch comments err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetListsContainingShow Returns all lists that contain this show.
// By default, personal lists are returned sorted by the most popular.
// The type and sort segments are sent only when t and sort are both set.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsLists
func (s *ShowsService) GetListsContainingShow(ctx context.Context, id string, t string, sort string, opts *uri.ListOptions) ([]*str.PersonalList, *str.Response, error) {
	var url string
	if t != consts.EmptyString && sort != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/lists/%s/%s", id, t, sort)
	} else {
		url = fmt.Sprintf("shows/%s/lists", id)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch lists url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.PersonalList{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found lists for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetShowCollectionProgress Returns collection progress for a show including details on all aired seasons and episodes.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsProgressCollection
func (s *ShowsService) GetShowCollectionProgress(ctx context.Context, id string, opts *uri.ListOptions) (*str.CollectionProgress, *str.Response, error) {
	var url string
	url = fmt.Sprintf("shows/%s/progress/collection", id)

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch collection progress url:" + url)

	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	collection := new(str.CollectionProgress)
	resp, err := s.client.Do(ctx, req, &collection)

	if err != nil {
		return nil, resp, err
	}

	return collection, resp, nil
}

// GetShowWatchedProgress Returns watched progress for a show including details on all aired seasons and episodes.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsProgressWatched
func (s *ShowsService) GetShowWatchedProgress(ctx context.Context, id string, opts *uri.ListOptions) (*str.WatchedProgress, *str.Response, error) {
	var url string
	url = fmt.Sprintf("shows/%s/progress/watched", id)

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch watched progress url:" + url)

	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	watched := new(str.WatchedProgress)
	resp, err := s.client.Do(ctx, req, &watched)

	if err != nil {
		return nil, resp, err
	}

	return watched, resp, nil
}

// ResetShowProgress Reset a show's progress when the user started re-watching the show.
// API docs: https://developer.trakt.tv/?section=reference&operation=postShowsProgressReset
func (s *ShowsService) ResetShowProgress(ctx context.Context, id string, progress *str.WatchedProgress) (*str.WatchedProgress, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/progress/watched/reset", id)
	req, err := s.client.NewRequest(http.MethodPost, url, progress)
	if err != nil {
		return nil, nil, err
	}

	respProgress := new(str.WatchedProgress)
	resp, err := s.client.Do(ctx, req, respProgress)
	if err != nil {
		return nil, nil, err
	}

	return respProgress, resp, nil
}

// UndoResetShowProgress Undo the reset and have watched progress use all watched history for the show.
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteShowsProgressUndoReset
func (s *ShowsService) UndoResetShowProgress(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("shows/%s/progress/watched/reset", id)
	s.client.debug("undo reset watched progress")
	req, err := s.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetShowRatings Returns rating (between 0 and 10) and distribution for a show.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsRatings
func (s *ShowsService) GetShowRatings(ctx context.Context, id string) (*str.ShowRatings, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/ratings", id)
	s.client.debug("fetch ratings url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.ShowRatings)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found ratings for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch ratings err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetRelatedShows Returns related and similar shows.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsRelated
func (s *ShowsService) GetRelatedShows(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.Show, *str.Response, error) {
	var url string
	url = fmt.Sprintf("shows/%s/related", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch related url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Show{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found related for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch related err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetShowStats Returns lots of show stats.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsStats
func (s *ShowsService) GetShowStats(ctx context.Context, id string) (*str.ShowStats, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/stats", id)
	s.client.debug("fetch stats url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.ShowStats)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found stats for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch stats err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetShowStudios Returns all studios for show.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsStudios
func (s *ShowsService) GetShowStudios(ctx context.Context, id string) ([]*str.Studio, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/studios", id)
	s.client.debug("fetch studios url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Studio{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found studios for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch studios err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetShowWatching Returns all users watching this show right now.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsWatching
func (s *ShowsService) GetShowWatching(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.UserProfile, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/watching", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch watching url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.UserProfile{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found watching for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch watching err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetShowVideos Returns all videos including trailers, teasers, clips, and featurettes.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsVideos
func (s *ShowsService) GetShowVideos(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.Video, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/videos", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch video url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Video{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found video for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch video err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// RefreshShowMetadata Queue this show for a full metadata and image refresh.
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API no longer serves it (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*ShowsService) RefreshShowMetadata(_ context.Context, _ string) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodPost, "shows/{id}/refresh")
}

// GetNextEpisode Returns the next scheduled to air episode.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsNextEpisode
func (s *ShowsService) GetNextEpisode(ctx context.Context, id string, opts *uri.ListOptions) (*str.Episode, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/next_episode", id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch next episode url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.Episode)
	resp, err := s.client.Do(ctx, req, &result)

	if err != nil {
		s.client.debug("fetch next episode err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetLastEpisode Returns the most recently aired episode.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsLastEpisode
func (s *ShowsService) GetLastEpisode(ctx context.Context, id string, opts *uri.ListOptions) (*str.Episode, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/last_episode", id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch last episode url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.Episode)
	resp, err := s.client.Do(ctx, req, &result)

	if err != nil {
		s.client.debug("fetch last episode err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetAllSeasonsForShow Returns all seasons for a show including the number of episodes in each season.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasons
func (s *ShowsService) GetAllSeasonsForShow(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.Season, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons", id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch all seasons url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := []*str.Season{}
	resp, err := s.client.Do(ctx, req, &result)

	if err != nil {
		s.client.debug("fetch seasons err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSingleSeasonsForShow Returns a single seasons for a show.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonInfo
func (s *ShowsService) GetSingleSeasonsForShow(ctx context.Context, id string, season int, opts *uri.ListOptions) (*str.Season, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/info", id, season)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch single seasons url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.Season)
	resp, err := s.client.Do(ctx, req, &result)

	if err != nil {
		s.client.debug("fetch seasons err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetAllEpisodesForSingleSeason Returns a single seasons for a show.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonEpisodes
func (s *ShowsService) GetAllEpisodesForSingleSeason(ctx context.Context, id string, season int, opts *uri.ListOptions) ([]*str.Episode, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d", id, season)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch season episodes url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := []*str.Episode{}
	resp, err := s.client.Do(ctx, req, &result)

	if err != nil {
		s.client.debug("fetch season episodes err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetAllSeasonTranslations Returns all translations for an season, including language and translated values for title and overview.
// An empty language returns all languages.
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonTranslations
func (s *ShowsService) GetAllSeasonTranslations(ctx context.Context, id string, season int, language string, opts *uri.ListOptions) ([]*str.Translation, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/translations", id, season)

	if len(language) > consts.ZeroValue {
		url = fmt.Sprintf("shows/%s/seasons/%d/translations/%s", id, season, language)
	}

	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	s.client.debug("fetch season translations url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := []*str.Translation{}
	resp, err := s.client.Do(ctx, req, &result)

	if err != nil {
		s.client.debug("fetch season translations err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetAllSeasonComments Returns all top level comments for a season.
// By default, the newest comments are returned first.
// Other sorting options include oldest, most likes, most replies, highest rated, lowest rated, and most plays..
// An empty sort uses the API default.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonComments
func (s *ShowsService) GetAllSeasonComments(ctx context.Context, id string, season int, sort string, opts *uri.ListOptions) ([]*str.Comment, *str.Response, error) {
	var url string
	if sort != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/seasons/%d/comments/%s", id, season, sort)
	} else {
		url = fmt.Sprintf("shows/%s/seasons/%d/comments", id, season)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch comments url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Comment{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found comments for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch comments err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetListsContainingSeason Returns all lists that contain this season.
// By default, personal lists are returned sorted by the most popular.
// The type and sort segments are sent only when t and sort are both set.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonLists
func (s *ShowsService) GetListsContainingSeason(ctx context.Context, id string, season int, t string, sort string, opts *uri.ListOptions) ([]*str.PersonalList, *str.Response, error) {
	var url string
	if t != consts.EmptyString && sort != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/seasons/%d/lists/%s/%s", id, season, t, sort)
	} else {
		url = fmt.Sprintf("shows/%s/seasons/%d/lists", id, season)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch lists url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.PersonalList{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found lists for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetListsContainingEpisode Returns all lists that contain this episode.
// By default, personal lists are returned sorted by the most popular.
// The type and sort segments are sent only when t and sort are both set.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeLists
func (s *ShowsService) GetListsContainingEpisode(ctx context.Context, id string, season int, episode int, t string, sort string, opts *uri.ListOptions) ([]*str.PersonalList, *str.Response, error) {
	var url string
	if t != consts.EmptyString && sort != consts.EmptyString {
		url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/lists/%s/%s", id, season, episode, t, sort)
	} else {
		url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/lists", id, season, episode)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch lists url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.PersonalList{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found lists for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllPeopleForSeason Returns all cast and crew for a season.
// Each cast member will have a characters array and a standard person object.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonPeople
func (s *ShowsService) GetAllPeopleForSeason(ctx context.Context, id string, season int, opts *uri.ListOptions) (*str.SeasonPeople, *str.Response, error) {
	var url string

	url = fmt.Sprintf("shows/%s/seasons/%d/people", id, season)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch season people url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.SeasonPeople)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found season people for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch season people err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetAllPeopleForEpisode Returns all cast and crew for an episode.
// Each cast member will have a characters array and a standard person object.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodePeople
func (s *ShowsService) GetAllPeopleForEpisode(ctx context.Context, id string, season int, episode int, opts *uri.ListOptions) (*str.EpisodePeople, *str.Response, error) {
	var url string

	url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/people", id, season, episode)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch episode people url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.EpisodePeople)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found episode people for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch episode people err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSeasonRatings Returns rating (between 0 and 10) and distribution for a season.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonRatings
func (s *ShowsService) GetSeasonRatings(ctx context.Context, id string, season int) (*str.SeasonRatings, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/seasons/%d/ratings", id, season)
	s.client.debug("fetch season ratings url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.SeasonRatings)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found season ratings for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch seasons ratings err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetEpisodeRatings Returns rating (between 0 and 10) and distribution for an episode.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeRatings
func (s *ShowsService) GetEpisodeRatings(ctx context.Context, id string, season int, episode int) (*str.EpisodeRatings, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/ratings", id, season, episode)
	s.client.debug("fetch episode ratings url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.EpisodeRatings)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found episode ratings for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch episode ratings err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSeasonStats Returns lots of season stats.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonStats
func (s *ShowsService) GetSeasonStats(ctx context.Context, id string, season int) (*str.SeasonStats, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/seasons/%d/stats", id, season)
	s.client.debug("fetch season stats url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.SeasonStats)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found season stats for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch season stats err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetEpisodeStats Returns lots of episode stats.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeStats
func (s *ShowsService) GetEpisodeStats(ctx context.Context, id string, season int, episode int) (*str.EpisodeStats, *str.Response, error) {
	url := fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/stats", id, season, episode)
	s.client.debug("fetch episode stats url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.EpisodeStats)
	resp, err := s.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found episode stats for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch episode stats err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSeasonsWatching Returns all users watching this season right now.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonWatching
func (s *ShowsService) GetSeasonsWatching(ctx context.Context, id string, season int, opts *uri.ListOptions) ([]*str.UserProfile, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/watching", id, season)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch seasons watching url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.UserProfile{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found season watching for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch season watching err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetEpisodesWatching Returns all users watching this episode right now.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeWatching
func (s *ShowsService) GetEpisodesWatching(ctx context.Context, id string, season int, episode int, opts *uri.ListOptions) ([]*str.UserProfile, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/watching", id, season, episode)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch episodes watching url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.UserProfile{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found episodes watching for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch episodes watching err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetSeasonsVideos Returns all videos including trailers, teasers, clips, and featurettes.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonVideos
func (s *ShowsService) GetSeasonsVideos(ctx context.Context, id string, season int, opts *uri.ListOptions) ([]*str.Video, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/videos", id, season)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch season video url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Video{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found season video for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch season video err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetEpisodeVideos Returns all videos including trailers, teasers, clips, and featurettes.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeVideos
func (s *ShowsService) GetEpisodeVideos(ctx context.Context, id string, season int, episode int, opts *uri.ListOptions) ([]*str.Video, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/videos", id, season, episode)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	s.client.debug("fetch episode video url:" + url)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Video{}
	resp, err := s.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found episode video for id/slug:%s", id)
	}

	if err != nil {
		s.client.debug("fetch episode video err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// ReportShow Report a show for moderator review.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postShowsReport
func (s *ShowsService) ReportShow(ctx context.Context, id string, report *str.ShowReport) (*str.Response, error) {
	var url = fmt.Sprintf("shows/%s/report", id)
	req, err := s.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		return resp, fmt.Errorf(consts.ShowReportPending, id)
	}
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// GetShowSentiments Returns sentiment counts for comments and reactions attached to a show.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSentiments
func (s *ShowsService) GetShowSentiments(ctx context.Context, id string) (*str.Sentiments, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/sentiments", id)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.Sentiments)
	resp, err := s.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetShowWatchNow Returns streaming and watch now sources for a show in the requested country.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsWatchnow
func (s *ShowsService) GetShowWatchNow(ctx context.Context, id string, country string, opts *uri.ListOptions) (map[string]*str.WatchNowSources, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/watchnow/%s", id, country)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := map[string]*str.WatchNowSources{}
	resp, err := s.client.Do(ctx, req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetShowJustwatchLinks Returns JustWatch links for a show in the requested country.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsJustwatchLink
func (s *ShowsService) GetShowJustwatchLinks(ctx context.Context, id string, country string) (map[string]string, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/watchnow/justwatch_links/%s", id, country)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := map[string]string{}
	resp, err := s.client.Do(ctx, req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// ReportSeason Report a season for moderator review.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postShowsSeasonReport
func (s *ShowsService) ReportSeason(ctx context.Context, id string, season int, report *str.SeasonReport) (*str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/report", id, season)
	req, err := s.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		return resp, fmt.Errorf(consts.SeasonReportPending, season, id)
	}
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// ReportEpisode Report an episode for moderator review.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postShowsEpisodeReport
func (s *ShowsService) ReportEpisode(ctx context.Context, id string, season int, episode int, report *str.EpisodeReport) (*str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/report", id, season, episode)
	req, err := s.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		return resp, fmt.Errorf(consts.EpisodeReportPending, season, episode, id)
	}
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// GetEpisodeWatchNow Returns streaming and watch now sources for an episode in the requested country.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsEpisodeWatchnow
func (s *ShowsService) GetEpisodeWatchNow(ctx context.Context, id string, season int, episode int, country string, opts *uri.ListOptions) (map[string]*str.WatchNowSources, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/episodes/%d/watchnow/%s", id, season, episode, country)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := map[string]*str.WatchNowSources{}
	resp, err := s.client.Do(ctx, req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSeasonJustwatchLinks Returns JustWatch links for a season in the requested country.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsSeasonJustwatchLink
func (s *ShowsService) GetSeasonJustwatchLinks(ctx context.Context, id string, season int, country string) (map[string]string, *str.Response, error) {
	var url = fmt.Sprintf("shows/%s/seasons/%d/watchnow/justwatch_links/%s", id, season, country)
	req, err := s.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := map[string]string{}
	resp, err := s.client.Do(ctx, req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// RefreshShowJustwatch Queue a refresh of the show's JustWatch links (VIP only).
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postShowsJustwatchRefresh
func (s *ShowsService) RefreshShowJustwatch(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("shows/%s/refresh/justwatch", id)
	req, err := s.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(ctx, req, nil)
}
