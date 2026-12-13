package trakt

import (
	"context"
	"net/http"

	"github.com/mfederowicz/trakt-sync/str"
)

// ScrobbleService  handles communication with the scrobble related
// methods of the Trakt API.
type ScrobbleService Service

// StartScrobble Start watching in a media server.
// API docs: https://developer.trakt.tv/?section=reference&operation=postScrobbleStart
func (s *ScrobbleService) StartScrobble(ctx context.Context, scrobble *str.Scrobble) (*str.Scrobble, *str.Response, error) {
	var url = "scrobble/start"
	s.client.debug("start scrobble")
	req, err := s.client.NewRequest(http.MethodPost, url, scrobble)
	if err != nil {
		return nil, nil, err
	}

	sc := new(str.Scrobble)
	resp, err := s.client.Do(ctx, req, sc)
	if err != nil {
		return sc, resp, err
	}

	return sc, resp, nil
}

// PauseScrobble Pause watching in a media server.
// API docs: https://developer.trakt.tv/?section=reference&operation=postScrobblePause
func (s *ScrobbleService) PauseScrobble(ctx context.Context, scrobble *str.Scrobble) (*str.Scrobble, *str.Response, error) {
	var url = "scrobble/pause"
	s.client.debug("pause scrobble")
	req, err := s.client.NewRequest(http.MethodPost, url, scrobble)
	if err != nil {
		return nil, nil, err
	}

	sc := new(str.Scrobble)
	resp, err := s.client.Do(ctx, req, sc)
	if err != nil {
		return sc, resp, err
	}

	return sc, resp, nil
}

// StopScrobble Stop watching in a media server.
// API docs: https://developer.trakt.tv/?section=reference&operation=postScrobbleStop
func (s *ScrobbleService) StopScrobble(ctx context.Context, scrobble *str.Scrobble) (*str.Scrobble, *str.Response, error) {
	var url = "scrobble/stop"
	s.client.debug("stop scrobble")
	req, err := s.client.NewRequest(http.MethodPost, url, scrobble)
	if err != nil {
		return nil, nil, err
	}

	sc := new(str.Scrobble)
	resp, err := s.client.Do(ctx, req, sc)
	if err != nil {
		return sc, resp, err
	}

	return sc, resp, nil
}
