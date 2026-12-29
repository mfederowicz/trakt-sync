package trakt

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// RecommendationsService  handles communication with the recommendations related
// methods of the Trakt API.
type RecommendationsService Service

// HideMovieRecommendation to hide a movie from getting recommended anymore..
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteRecommendationsMoviesHide
func (m *RecommendationsService) HideMovieRecommendation(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("recommendations/movies/%s", id)
	m.client.debug("hide recommendations")
	req, err := m.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := m.client.Do(ctx, req, nil)
	if resp != nil && resp.StatusCode == http.StatusNotFound {
		err = fmt.Errorf(consts.RecommendationNotFoundWithID, id)
	}

	if err != nil {
		return nil, err
	}

	return resp, nil
}

// HideShowRecommendation to hide a show from getting recommended anymore.
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteRecommendationsShowsHide
func (m *RecommendationsService) HideShowRecommendation(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("recommendations/shows/%s", id)
	m.client.debug("hide recommendations")
	req, err := m.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := m.client.Do(ctx, req, nil)
	if resp != nil && resp.StatusCode == http.StatusNotFound {
		err = fmt.Errorf(consts.RecommendationNotFoundWithID, id)
	}

	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetMovieRecommendations Movie recommendations for a user.
// API docs: https://developer.trakt.tv/?section=reference&operation=getRecommendationsMoviesRecommend
func (m *RecommendationsService) GetMovieRecommendations(ctx context.Context, opts *uri.ListOptions) ([]*str.Recommendation, *str.Response, error) {
	var url = "recommendations/movies"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch recommendations url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Recommendation{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch recommendations err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetShowRecommendations Show recommendations for a user.
// API docs: https://developer.trakt.tv/?section=reference&operation=getRecommendationsShowsRecommend
func (m *RecommendationsService) GetShowRecommendations(ctx context.Context, opts *uri.ListOptions) ([]*str.Recommendation, *str.Response, error) {
	var url = "recommendations/shows"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	m.client.debug("fetch recommendations url:" + url)
	req, err := m.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.Recommendation{}
	resp, err := m.client.Do(ctx, req, &list)

	if err != nil {
		m.client.debug("fetch recommendations err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetPeopleRecommendations Up to 24 people the user may want to follow, without the ones they already follow or hid (VIP only).
// API docs: https://developer.trakt.tv/?section=reference&operation=getRecommendationsPeopleRecommend
func (m *RecommendationsService) GetPeopleRecommendations(ctx context.Context) (*str.RecommendedPeople, *str.Response, error) {
	req, err := m.client.NewRequest(http.MethodGet, "recommendations/people", nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.RecommendedPeople)
	resp, err := m.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// HidePersonRecommendation to hide a person from getting recommended anymore (VIP only).
// API docs: https://developer.trakt.tv/?section=reference&operation=postRecommendationsPeopleHide
func (m *RecommendationsService) HidePersonRecommendation(ctx context.Context, id string) (*str.Response, error) {
	return m.changePersonRecommendation(ctx, http.MethodPost, id)
}

// UnhidePersonRecommendation to let a hidden person get recommended again (VIP only).
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteRecommendationsPeopleUnhide
func (m *RecommendationsService) UnhidePersonRecommendation(ctx context.Context, id string) (*str.Response, error) {
	return m.changePersonRecommendation(ctx, http.MethodDelete, id)
}

func (m *RecommendationsService) changePersonRecommendation(ctx context.Context, method string, id string) (*str.Response, error) {
	var url = fmt.Sprintf("recommendations/people/%s/hide", id)
	req, err := m.client.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}

	return m.client.Do(ctx, req, nil)
}
