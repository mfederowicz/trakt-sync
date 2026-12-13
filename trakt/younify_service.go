package trakt

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
)

// YounifyService handles communication with the younify (streaming service connections) related
// methods of the Trakt API.
type YounifyService Service

// GetConnections Lists every connectable streaming service with the user's connection status.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getYounifyConnections
func (y *YounifyService) GetConnections(ctx context.Context) ([]*str.YounifyConnection, *str.Response, error) {
	req, err := y.client.NewRequest(http.MethodGet, "younify/connections", nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.YounifyConnection{}
	resp, err := y.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// Connect Creates a signed web auth URL to connect a streaming service.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postYounifyConnect
func (y *YounifyService) Connect(ctx context.Context, connect *str.YounifyConnect) (*str.YounifyConnectResult, *str.Response, error) {
	req, err := y.client.NewRequest(http.MethodPost, "younify/connect", connect)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.YounifyConnectResult)
	resp, err := y.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// RefreshService Queues a re-sync of a connected streaming service; allData forces a full re-sync.
// A nil refresh sends no body; SkipSync only marks the service as synced now.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postYounifyRefresh
// API docs: https://developer.trakt.tv/?section=reference&operation=postYounifyRefreshAll
func (y *YounifyService) RefreshService(ctx context.Context, serviceID string, allData bool, refresh *str.YounifyRefresh) (*str.Response, error) {
	var url = fmt.Sprintf("younify/users/refresh/%s", serviceID)
	if allData {
		url = fmt.Sprintf("%s/%s", url, consts.AllDataSegment)
	}
	// a nil *str.YounifyRefresh in an any is not nil, so the body is set only when there is one
	var body any
	if refresh != nil {
		body = refresh
	}
	req, err := y.client.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}

	return y.client.Do(ctx, req, nil)
}

// RefreshServiceByBody Queues a re-sync of the connected streaming service named in the body.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postYounifyRefreshService
func (y *YounifyService) RefreshServiceByBody(ctx context.Context, refresh *str.YounifyRefreshService) (*str.Response, error) {
	req, err := y.client.NewRequest(http.MethodPost, "younify/users/refresh", refresh)
	if err != nil {
		return nil, err
	}

	return y.client.Do(ctx, req, nil)
}

// DisconnectService Unlinks a streaming service from the user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteYounifyDisconnect
func (y *YounifyService) DisconnectService(ctx context.Context, serviceID string) (*str.Response, error) {
	var url = fmt.Sprintf("younify/users/services/%s", serviceID)
	req, err := y.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	return y.client.Do(ctx, req, nil)
}
