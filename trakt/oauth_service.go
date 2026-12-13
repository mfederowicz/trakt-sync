package trakt

import (
	"context"
	"net/http"

	"github.com/mfederowicz/trakt-sync/str"
)

// OauthService handles communication with the oauth related
// methods of the Trakt API. Its requests go to Client.AuthURL (https://auth.trakt.tv/ by default).
//
// API docs: https://developer.trakt.tv/docs/authentication-oauth
type OauthService Service

// GenerateNewDeviceCodes Generate new codes to start the device authentication process.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postOauthDeviceCode
func (o *OauthService) GenerateNewDeviceCodes(ctx context.Context, code *str.NewDeviceCode) (*str.DeviceCode, *str.Response, error) {
	u := "oauth/device/code"
	req, err := o.client.newAuthRequest("POST", u, code)
	if err != nil {
		return nil, nil, err
	}

	d := new(str.DeviceCode)
	resp, err := o.client.Do(ctx, req, d)
	if err != nil {
		return nil, resp, err
	}

	return d, resp, nil
}

// PollForAccessToken Use the device_code and poll at the interval (in seconds) to check if the user has authorized you app.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postOauthDeviceToken
func (o *OauthService) PollForAccessToken(ctx context.Context, deviceToken *str.NewDeviceToken) (*str.DeviceToken, *str.Response, error) {
	u := "oauth/device/token"
	req, err := o.client.newAuthRequest("POST", u, deviceToken)
	if err != nil {
		return nil, nil, err
	}

	d := new(str.DeviceToken)
	resp, err := o.client.Do(ctx, req, d)
	if err != nil {
		return nil, resp, err
	}

	return d, resp, nil
}

// ExchangeRefreshTokenForAccessToken Use the refresh_token to get a new access_token
// without asking the user to re-authenticate. The access_token is valid for 3 months
// before it needs to be refreshed again.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postOauthToken
func (o *OauthService) ExchangeRefreshTokenForAccessToken(ctx context.Context, deviceToken *str.CurrentDeviceToken) (*str.DeviceToken, *str.Response, error) {
	u := "oauth/token"
	req, err := o.client.newAuthRequest(http.MethodPost, u, deviceToken)
	if err != nil {
		return nil, nil, err
	}

	d := new(str.DeviceToken)
	resp, err := o.client.Do(ctx, req, d)
	if err != nil {
		return nil, resp, err
	}

	return d, resp, nil
}
