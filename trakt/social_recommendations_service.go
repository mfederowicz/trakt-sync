package trakt

import (
	"context"
	"net/http"

	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// SocialRecommendationsService handles communication with the social recommendations related
// methods of the Trakt API.
type SocialRecommendationsService Service

// GetSocialMovieRecommendations Returns movie recommendations based on the authenticated user social graph.
//
// API docs: https://docs.trakt.tv/reference/getsocial_recommendationsmoviesrecommend
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API no longer serves it (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*SocialRecommendationsService) GetSocialMovieRecommendations(_ context.Context, _ *uri.ListOptions) ([]*str.Recommendation, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "social_recommendations/movies")
}

// GetSocialShowRecommendations Returns show recommendations based on the authenticated user social graph.
//
// API docs: https://docs.trakt.tv/reference/getsocial_recommendationsshowsrecommend
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API no longer serves it (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*SocialRecommendationsService) GetSocialShowRecommendations(_ context.Context, _ *uri.ListOptions) ([]*str.Recommendation, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "social_recommendations/shows")
}
