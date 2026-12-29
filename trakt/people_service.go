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

// PeopleService  handles communication with the people related
// methods of the Trakt API.
type PeopleService Service

// GetListsContainingThisPerson Returns all lists that contain this person.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getPeopleLists
//
// Deprecated: Trakt deprecated this endpoint in its API contract on 2026-10-20: lists no longer hold people, so it
// always returns an empty list. The method still sends its request; in a later release it will return an
// *EndpointRemovedError instead, and then be removed.
func (p *PeopleService) GetListsContainingThisPerson(ctx context.Context, id string, typeString string, sort string, opts *uri.ListOptions) ([]*str.PersonalList, *str.Response, error) {
	if err := lockedEndpoint(http.MethodGet, "people/{id}/lists/{type}/{sort}"); err != nil {
		return nil, nil, err
	}
	var url string

	url = fmt.Sprintf("people/%s/lists/%s/%s", id, typeString, sort)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}
	p.client.debug("fetch lists url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.PersonalList{}
	resp, err := p.client.Do(ctx, req, &list)

	if err != nil {
		p.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllPeopleForShow Returns all cast and crew for a show.
// Each cast member will have a characters array and a standard person object.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getShowsPeople
func (p *PeopleService) GetAllPeopleForShow(ctx context.Context, id string, opts *uri.ListOptions) (*str.ShowPeople, *str.Response, error) {
	var url string

	url = fmt.Sprintf("shows/%s/people", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	p.client.debug("fetch people url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	result := new(str.ShowPeople)
	resp, err := p.client.Do(ctx, req, &result)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return nil, nil, fmt.Errorf("not found people for id/slug:%s", id)
	}

	if err != nil {
		p.client.debug("fetch people err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetMovieCredits Returns all movies where this person is in the cast or crew.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getPeopleMovies
func (p *PeopleService) GetMovieCredits(ctx context.Context, id string, opts *uri.ListOptions) (*str.PersonMovies, *str.Response, error) {
	var url = fmt.Sprintf("people/%s/movies", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	p.client.debug("fetch movie credits url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.PersonMovies)
	resp, err := p.client.Do(ctx, req, &result)

	if err != nil {
		p.client.debug("fetch person err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetShowCredits Returns all shows where this person is in the cast or crew, including the episode_count for which they appear.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getPeopleShows
func (p *PeopleService) GetShowCredits(ctx context.Context, id string, opts *uri.ListOptions) (*str.PersonShows, *str.Response, error) {
	var url = fmt.Sprintf("people/%s/shows", id)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}

	p.client.debug("fetch shows credits url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.PersonShows)
	resp, err := p.client.Do(ctx, req, &result)

	if err != nil {
		p.client.debug("fetch shows credits err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetShowEpisodeCredits Returns the episodes of one show this person is credited on, sorted by season then
// episode number, without specials.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getPeopleShowEpisodes
func (p *PeopleService) GetShowEpisodeCredits(ctx context.Context, id string, showID string, opts *uri.ListOptions) ([]*str.PersonShowEpisodeCredit, *str.Response, error) {
	var url = fmt.Sprintf("people/%s/shows/%s/episodes", id, showID)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	p.client.debug("fetch show episode credits url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.PersonShowEpisodeCredit{}
	resp, err := p.client.Do(ctx, req, &list)
	if err != nil {
		p.client.debug("fetch show episode credits err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetSinglePerson Returns a single person's details.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getPeopleSummary
func (p *PeopleService) GetSinglePerson(ctx context.Context, id string, opts *uri.ListOptions) (*str.Person, *str.Response, error) {
	var url string

	url = fmt.Sprintf("people/%s", id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	p.client.debug("fetch person url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.Person)
	resp, err := p.client.Do(ctx, req, &result)

	if err != nil {
		p.client.debug("fetch person err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// GetRecentlyUpdatedPeople Returns all people updated since the specified UTC date and time.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getPeopleUpdates
func (p *PeopleService) GetRecentlyUpdatedPeople(ctx context.Context, startDate string, opts *uri.ListOptions) ([]*str.PersonItem, *str.Response, error) {
	var url string

	url = fmt.Sprintf("people/updates/%s", startDate)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	p.client.debug("fetch updates url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.PersonItem{}
	resp, err := p.client.Do(ctx, req, &list)

	if err != nil {
		p.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetRecentlyUpdatedPeopleTraktIDs Returns all people Trakt IDs updated since the specified UTC date and time.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getPeopleUpdatedIds
func (p *PeopleService) GetRecentlyUpdatedPeopleTraktIDs(ctx context.Context, startDate string, opts *uri.ListOptions) ([]*int, *str.Response, error) {
	var url string

	url = fmt.Sprintf("people/updates/id/%s", startDate)
	url, err := uri.AddQuery(url, opts)

	if err != nil {
		return nil, nil, err
	}
	p.client.debug("fetch updates url:" + url)
	req, err := p.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*int{}
	resp, err := p.client.Do(ctx, req, &list)

	if err != nil {
		p.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// RefreshPersonMetadata Queue this person for a full metadata and image refresh.
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API no longer serves it (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*PeopleService) RefreshPersonMetadata(_ context.Context, _ string) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodPost, "people/{id}/refresh")
}

// ReportPerson Report a person for moderator review.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postPeopleReport
func (p *PeopleService) ReportPerson(ctx context.Context, id string, report *str.PersonReport) (*str.Response, error) {
	var url = fmt.Sprintf("people/%s/report", id)
	req, err := p.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(ctx, req, nil)
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		return resp, fmt.Errorf(consts.PersonReportPending, id)
	}
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// FollowPerson Follow an actor, director, writer or creator (VIP only). The response status is 201 for a new follow
// and 200 when the user already follows the person. A person who cannot be followed gives a *ConflictError.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postPeopleFollow
func (p *PeopleService) FollowPerson(ctx context.Context, id string) (*str.FollowedPerson, *str.Response, error) {
	var url = fmt.Sprintf("people/%s/follow", id)
	req, err := p.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.FollowedPerson)
	resp, err := p.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// UnfollowPerson Stop following a person. It also succeeds when the user did not follow them.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=deletePeopleUnfollow
func (p *PeopleService) UnfollowPerson(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("people/%s/follow", id)
	req, err := p.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}

	return resp, nil
}
