package trakt

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// CalendarsService  handles communication with the calendars related
// methods of the Trakt API.
type CalendarsService Service

// GetDVDReleases Returns all movies with a DVD release date during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsDvdReleases
func (c *CalendarsService) GetDVDReleases(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var urlStr = fmt.Sprintf("calendars/%s/dvd/%s/%d", actionType, startDate, days)
	url, err := uri.AddQuery(urlStr, opts)
	if err != nil {
		return nil, nil, err
	}

	c.client.debug("fetch dvd calendars url:" + url)
	req, err := c.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CalendarList{}
	resp, err := c.client.Do(ctx, req, &list)

	if err != nil {
		c.client.debug("fetch dvd calendars err:", err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetMovies Returns all movies with a release date during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsMovies
func (c *CalendarsService) GetMovies(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/%s/movies/%s/%d", actionType, startDate, days)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	c.client.debug("fetch movies calendars url:" + url)
	req, err := c.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CalendarList{}
	resp, err := c.client.Do(ctx, req, &list)

	if err != nil {
		c.client.debug("fetch movies calendars err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetSeasonPremieres Returns all show premieres (mid_season_premiere, season_premiere, series_premiere) airing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsSeasonPremieres
func (c *CalendarsService) GetSeasonPremieres(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/%s/shows/premieres/%s/%d", actionType, startDate, days)

	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	c.client.debug("fetch season premieres url:" + url)
	req, err := c.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CalendarList{}
	resp, err := c.client.Do(ctx, req, &list)

	if err != nil {
		c.client.debug("fetch season premieres err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetShows Returns all shows airing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsShows
func (c *CalendarsService) GetShows(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/%s/shows/%s/%d", actionType, startDate, days)

	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	c.client.debug("fetch shows calendars url:" + url)
	req, err := c.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CalendarList{}
	resp, err := c.client.Do(ctx, req, &list)

	if err != nil {
		c.client.debug("fetch shows calendars err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetNewShows Returns all new show premieres airing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsNewShows
func (c *CalendarsService) GetNewShows(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/%s/shows/new/%s/%d", actionType, startDate, days)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	c.client.debug("fetch new shows calendars url:" + url)
	req, err := c.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CalendarList{}
	resp, err := c.client.Do(ctx, req, &list)

	if err != nil {
		c.client.debug("fetch new shows calendars err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetFinales Returns all show finales (mid_season_finale, season_finale, series_finale) airing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsFinales
func (c *CalendarsService) GetFinales(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/%s/shows/finales/%s/%d", actionType, startDate, days)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	c.client.debug("fetch finales calendars url:" + url)
	req, err := c.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CalendarList{}
	resp, err := c.client.Do(ctx, req, &list)

	if err != nil {
		c.client.debug("fetch finales calendars err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetMedia Returns all movies and shows releasing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsMedia
func (c *CalendarsService) GetMedia(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/%s/media/%s/%d", actionType, startDate, days)
	return c.fetchCalendarList(ctx, url, opts)
}

// GetStreamingReleases Returns all movies with a streaming release date during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsStreaming
func (c *CalendarsService) GetStreamingReleases(ctx context.Context, actionType string, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/%s/streaming/%s/%d", actionType, startDate, days)
	return c.fetchCalendarList(ctx, url, opts)
}

// GetHotReleases Returns hot movies and shows releasing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsReleasesHot
func (c *CalendarsService) GetHotReleases(ctx context.Context, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/releases/hot/%s/%d", startDate, days)
	return c.fetchCalendarList(ctx, url, opts)
}

// GetHotPremieres Returns hot show premieres airing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsReleasesHotPremieres
func (c *CalendarsService) GetHotPremieres(ctx context.Context, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/releases/hot/premieres/%s/%d", startDate, days)
	return c.fetchCalendarList(ctx, url, opts)
}

// GetHotNewShows Returns hot new shows premiering during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsReleasesHotNew
func (c *CalendarsService) GetHotNewShows(ctx context.Context, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/releases/hot/new/%s/%d", startDate, days)
	return c.fetchCalendarList(ctx, url, opts)
}

// GetHotFinales Returns hot show finales airing during the time period specified.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getCalendarsReleasesHotFinales
func (c *CalendarsService) GetHotFinales(ctx context.Context, startDate string, days int, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	var url = fmt.Sprintf("calendars/releases/hot/finales/%s/%d", startDate, days)
	return c.fetchCalendarList(ctx, url, opts)
}

func (c *CalendarsService) fetchCalendarList(ctx context.Context, url string, opts *uri.ListOptions) ([]*str.CalendarList, *str.Response, error) {
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := c.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CalendarList{}
	resp, err := c.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}
