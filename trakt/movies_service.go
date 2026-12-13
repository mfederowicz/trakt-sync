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

// MoviesService  handles communication with the movies related
// methods of the Trakt API.
type MoviesService Service

// GetMovie Returns movie object.
func (m *MoviesService) GetMovie(ctx context.Context, id string, opts *uri.ListOptions) (*str.Movie, *str.Response, error) {
	var url = fmt.Sprintf("movies/%s", id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movie url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	movie := new(str.Movie)
	resp, err := m.client.Do(ctx, req, &movie)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found movie for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch movie err:" + err.Error())
		return nil, resp, err
	}

	return movie, resp, nil
}

// GetTrendingMovies Returns the most watched movies over the last 24 hours.
// Movies with the most watchers are returned first.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesTrending
func (m *MoviesService) GetTrendingMovies(ctx context.Context, opts *uri.ListOptions) ([]*str.MoviesItem, *str.Response, error) {
	var url = "movies/trending"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetPopularMovies Returns the most popular movies.
// Popularity is calculated using the rating percentage and the number of ratings.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesPopular
func (m *MoviesService) GetPopularMovies(ctx context.Context, opts *uri.ListOptions) ([]*str.Movie, *str.Response, error) {
	var url = "movies/popular"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Movie{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetFavoritedMovies Returns the most favorited movies in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesFavorited
func (m *MoviesService) GetFavoritedMovies(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.MoviesItem, *str.Response, error) {
	var url = fmt.Sprintf("movies/favorited/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetPlayedMovies Returns the most played (a single user can watch multiple times) movies in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesPlayed
func (m *MoviesService) GetPlayedMovies(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.MoviesItem, *str.Response, error) {
	var url = fmt.Sprintf("movies/played/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetWatchedMovies  Returns the most watched (unique users) movies in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesWatched
func (m *MoviesService) GetWatchedMovies(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.MoviesItem, *str.Response, error) {
	var url = fmt.Sprintf("movies/watched/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetCollectedMovies Returns the most collected (unique users) movies in the specified time period, defaulting to weekly.
// All stats are relative to the specific time period.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesCollected
func (m *MoviesService) GetCollectedMovies(ctx context.Context, opts *uri.ListOptions, period string) ([]*str.MoviesItem, *str.Response, error) {
	var url = fmt.Sprintf("movies/collected/%s", period)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAnticipatedMovies Returns the most anticipated movies based on the number of lists a movie appears on.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesAnticipated
func (m *MoviesService) GetAnticipatedMovies(ctx context.Context, opts *uri.ListOptions) ([]*str.MoviesItem, *str.Response, error) {
	var url = "movies/anticipated"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAnticipatedRecommendations Returns unreleased movies ranked for the taste of the user, at most 100 in total.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesAnticipatedRecommendations
func (m *MoviesService) GetAnticipatedRecommendations(ctx context.Context, opts *uri.ListOptions) ([]*str.AnticipatedRecommendation, *str.Response, error) {
	var url = "movies/recommendations/anticipated"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.AnticipatedRecommendation{}
	resp, err := m.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetBoxoffice Returns the top 10 grossing movies in the U.S. box office last weekend. Updated every Monday morning.
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesBoxoffice
func (m *MoviesService) GetBoxoffice(ctx context.Context, opts *uri.ListOptions) ([]*str.MoviesItem, *str.Response, error) {
	var url = "movies/boxoffice"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch movies url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch movies err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetRecentlyUpdatedMovies Returns all movies updated since the specified UTC date and time.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesUpdates
func (m *MoviesService) GetRecentlyUpdatedMovies(ctx context.Context, startDate string, opts *uri.ListOptions) ([]*str.MoviesItem, *str.Response, error) {
	var url string

	url = fmt.Sprintf("movies/updates/%s", startDate)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch updates url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.MoviesItem{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch updates err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetRecentlyUpdatedMoviesTraktIDs Returns all movie Trakt IDs updated since the specified UTC date and time.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesUpdatedIds
func (m *MoviesService) GetRecentlyUpdatedMoviesTraktIDs(ctx context.Context, startDate string, opts *uri.ListOptions) ([]*int, *str.Response, error) {
	var url string

	url = fmt.Sprintf("movies/updates/id/%s", startDate)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch updates url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*int{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch updates err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllMovieAliases Returns all title aliases for a movie. Includes country where name is different.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesAliases
func (m *MoviesService) GetAllMovieAliases(ctx context.Context, id string) ([]*str.Alias, *str.Response, error) {
	url := fmt.Sprintf("movies/%s/aliases", id)
	m.client.debug("fetch aliases url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Alias{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found aliases for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch aliases err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllMovieReleases Returns all releases for a movie including country, certification, release date, release type, and note.
// An empty country returns the releases of all countries.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesReleases
func (m *MoviesService) GetAllMovieReleases(ctx context.Context, id string, country string) ([]*str.Release, *str.Response, error) {
	var url string
	if country != consts.EmptyString {
		url = fmt.Sprintf("movies/%s/releases/%s", id, country)
	} else {
		url = fmt.Sprintf("movies/%s/releases", id)
	}

	m.client.debug("fetch releases url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Release{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found releases for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch releases err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllMovieTranslations Returns all translations for a movie, including language and translated values for title, tagline and overview.
// An empty language returns all languages.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesTranslations
func (m *MoviesService) GetAllMovieTranslations(ctx context.Context, id string, language string) ([]*str.Translation, *str.Response, error) {
	var url string
	if language != consts.EmptyString {
		url = fmt.Sprintf("movies/%s/translations/%s", id, language)
	} else {
		url = fmt.Sprintf("movies/%s/translations", id)
	}

	m.client.debug("fetch translations url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Translation{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found translations for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch translations err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllMovieComments Returns all top level comments for a movie.
// By default, the newest comments are returned first.
// Other sorting options include oldest, most likes, most replies, highest rated, lowest rated, and most plays..
// An empty sort uses the API default.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesComments
func (m *MoviesService) GetAllMovieComments(ctx context.Context, id string, sort string, opts *uri.ListOptions) ([]*str.Comment, *str.Response, error) {
	var url string
	if sort != consts.EmptyString {
		url = fmt.Sprintf("movies/%s/comments/%s", id, sort)
	} else {
		url = fmt.Sprintf("movies/%s/comments", id)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	m.client.debug("fetch comments url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Comment{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found comments for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch comments err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetListsContainingMovie Returns all lists that contain this movie.
// By default, personal lists are returned sorted by the most popular.
// The type and sort segments are sent only when t and sort are both set.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesLists
func (m *MoviesService) GetListsContainingMovie(ctx context.Context, id string, t string, sort string, opts *uri.ListOptions) ([]*str.PersonalList, *str.Response, error) {
	var url string
	if t != consts.EmptyString && sort != consts.EmptyString {
		url = fmt.Sprintf("movies/%s/lists/%s/%s", id, t, sort)
	} else {
		url = fmt.Sprintf("movies/%s/lists", id)
	}

	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	m.client.debug("fetch lists url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.PersonalList{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found lists for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllPeopleForMovie Returns all cast and crew for a movie.
// Each cast member will have a characters array and a standard person object.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesPeople
func (m *MoviesService) GetAllPeopleForMovie(ctx context.Context, id string, opts *uri.ListOptions) (*str.MoviePeople, *str.Response, error) {
	var url string

	url = fmt.Sprintf("movies/%s/people", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	m.client.debug("fetch people url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.MoviePeople)
	resp, err := m.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found people for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch people err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetMovieRatings Returns rating (between 0 and 10) and distribution for a movie.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesRatings
func (m *MoviesService) GetMovieRatings(ctx context.Context, id string) (*str.MovieRatings, *str.Response, error) {
	url := fmt.Sprintf("movies/%s/ratings", id)
	m.client.debug("fetch ratings url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.MovieRatings)
	resp, err := m.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found ratings for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch ratings err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetRelatedMovies Returns related and similar movies.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesRelated
func (m *MoviesService) GetRelatedMovies(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.Movie, *str.Response, error) {
	var url string
	url = fmt.Sprintf("movies/%s/related", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	m.client.debug("fetch related url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Movie{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found related for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch related err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetMovieStats Returns lots of movie stats.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesStats
func (m *MoviesService) GetMovieStats(ctx context.Context, id string) (*str.MovieStats, *str.Response, error) {
	url := fmt.Sprintf("movies/%s/stats", id)
	m.client.debug("fetch stats url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.MovieStats)
	resp, err := m.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found stats for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch stats err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetMovieStudios Returns all studios for movie.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesStudios
func (m *MoviesService) GetMovieStudios(ctx context.Context, id string) ([]*str.Studio, *str.Response, error) {
	var url = fmt.Sprintf("movies/%s/studios", id)
	m.client.debug("fetch studios url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Studio{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found studios for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch studios err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetMovieWatching Returns all users watching this movie right now.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesWatching
func (m *MoviesService) GetMovieWatching(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.UserProfile, *str.Response, error) {
	var url = fmt.Sprintf("movies/%s/watching", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	m.client.debug("fetch watching url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.UserProfile{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found watching for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch watching err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetMovieVideos Returns all videos including trailers, teasers, clips, and featurettes.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesVideos
func (m *MoviesService) GetMovieVideos(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.Video, *str.Response, error) {
	var url = fmt.Sprintf("movies/%s/videos", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	m.client.debug("fetch video url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Video{}
	resp, err := m.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found video for id/slug:%s", id)
	}

	if err != nil {
		m.client.debug("fetch video err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// RefreshMovieMetadata Queue this movie for a full metadata and image refresh.
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API no longer serves it (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*MoviesService) RefreshMovieMetadata(_ context.Context, _ string) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodPost, "movies/{id}/refresh")
}

// GetHotMovies Returns hot movies, based on current list activity.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-17; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*MoviesService) GetHotMovies(_ context.Context, _ *uri.ListOptions) ([]*str.MoviesItem, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "movies/hot")
}

// GetStreamingMovies Returns the most streamed movies in the specified time period.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-17; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*MoviesService) GetStreamingMovies(_ context.Context, _ string, _ *uri.ListOptions) ([]*str.MoviesItem, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "movies/streaming/{period}")
}

// ReportMovie Report a movie for moderator review.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postMoviesReport
func (m *MoviesService) ReportMovie(ctx context.Context, id string, report *str.MovieReport) (*str.Response, error) {
	var url = fmt.Sprintf("movies/%s/report", id)
	req, err := m.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, err
	}

	resp, err := m.client.Do(ctx, req, nil)
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		return resp, fmt.Errorf(consts.MovieReportPending, id)
	}
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// RefreshMovieJustwatch Queue a refresh of the movie's JustWatch links (VIP only).
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postMoviesJustwatchRefresh
func (m *MoviesService) RefreshMovieJustwatch(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("movies/%s/refresh/justwatch", id)
	req, err := m.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}

	return m.client.Do(ctx, req, nil)
}

// GetMovieSentiments Returns sentiment counts for comments and reactions attached to a movie.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesSentiments
func (m *MoviesService) GetMovieSentiments(ctx context.Context, id string) (*str.Sentiments, *str.Response, error) {
	var url = fmt.Sprintf("movies/%s/sentiments", id)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.Sentiments)
	resp, err := m.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetMovieWatchNow Returns streaming and watch now sources for a movie in the requested country.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesWatchnow
func (m *MoviesService) GetMovieWatchNow(ctx context.Context, id string, country string, opts *uri.ListOptions) (map[string]*str.WatchNowSources, *str.Response, error) {
	var url = fmt.Sprintf("movies/%s/watchnow/%s", id, country)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := map[string]*str.WatchNowSources{}
	resp, err := m.client.Do(ctx, req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetMovieJustwatchLinks Returns JustWatch links for a movie in the requested country.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getMoviesJustwatchLink
func (m *MoviesService) GetMovieJustwatchLinks(ctx context.Context, id string, country string) (map[string]string, *str.Response, error) {
	var url = fmt.Sprintf("movies/%s/watchnow/justwatch_links/%s", id, country)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := map[string]string{}
	resp, err := m.client.Do(ctx, req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}
