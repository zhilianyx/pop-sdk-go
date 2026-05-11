package pop

import (
	"encoding/json"
	"strconv"
	"strings"
)

// flexInt64 accepts both JSON number and quoted-number string.
// PDD occasionally returns numeric IDs as strings.
type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		*f = flexInt64(n)
		return nil
	}
	var n int64
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*f = flexInt64(n)
	return nil
}

// flexString accepts both a JSON string and a JSON array of strings (joined by space).
// PDD occasionally returns scope as []string instead of string.
type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '[' {
		var arr []string
		if err := json.Unmarshal(b, &arr); err != nil {
			return err
		}
		*f = flexString(strings.Join(arr, " "))
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*f = flexString(s)
	return nil
}

// authTokenCreateRequest implements PopBaseRequest for token generation.
type authTokenCreateRequest struct {
	BaseRequest
	Code string
}

func (r *authTokenCreateRequest) GetType() string { return "pdd.pop.auth.token.create" }
func (r *authTokenCreateRequest) GetUserParams() map[string]string {
	return map[string]string{"code": r.Code}
}

// authTokenRefreshRequest implements PopBaseRequest for token refresh.
type authTokenRefreshRequest struct {
	BaseRequest
	RefreshToken string
}

func (r *authTokenRefreshRequest) GetType() string { return "pdd.pop.auth.token.refresh" }
func (r *authTokenRefreshRequest) GetUserParams() map[string]string {
	return map[string]string{"refresh_token": r.RefreshToken}
}

// AccessTokenResponse holds the token data returned by PDD OAuth endpoints.
type AccessTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresAt    int64  `json:"expires_at"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OwnerID      int64  `json:"owner_id"`
	OwnerName    string `json:"owner_name"`
	Scope        string `json:"scope"`
}

// UnmarshalJSON handles PDD returning owner_id as either number or quoted string.
func (r *AccessTokenResponse) UnmarshalJSON(b []byte) error {
	type wire struct {
		AccessToken  string     `json:"access_token"`
		ExpiresAt    int64      `json:"expires_at"`
		ExpiresIn    int64      `json:"expires_in"`
		RefreshToken string     `json:"refresh_token"`
		OwnerID      flexInt64  `json:"owner_id"`
		OwnerName    string     `json:"owner_name"`
		Scope        flexString `json:"scope"`
	}
	var w wire
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	r.AccessToken = w.AccessToken
	r.ExpiresAt = w.ExpiresAt
	r.ExpiresIn = w.ExpiresIn
	r.RefreshToken = w.RefreshToken
	r.OwnerID = int64(w.OwnerID)
	r.OwnerName = w.OwnerName
	r.Scope = string(w.Scope)
	return nil
}

type tokenCreateOuter struct {
	Response *AccessTokenResponse `json:"pop_auth_token_create_response"`
}

type tokenRefreshOuter struct {
	Response *AccessTokenResponse `json:"pop_auth_token_refresh_response"`
}

// PopAccessTokenClient manages PDD OAuth tokens.
type PopAccessTokenClient struct {
	inner *PopHttpClient
}

// NewPopAccessTokenClient creates a token client using the default POP endpoint.
func NewPopAccessTokenClient(clientID, clientSecret string) *PopAccessTokenClient {
	return &PopAccessTokenClient{inner: NewPopHttpClient(clientID, clientSecret, nil)}
}

// Generate exchanges an auth code for an access token.
func (c *PopAccessTokenClient) Generate(code string) (*AccessTokenResponse, error) {
	req := &authTokenCreateRequest{Code: code}
	var outer tokenCreateOuter
	if err := c.inner.SyncInvoke(req, nil, &outer); err != nil {
		return nil, err
	}
	return outer.Response, nil
}

// Refresh exchanges a refresh token for a new access token.
func (c *PopAccessTokenClient) Refresh(refreshToken string) (*AccessTokenResponse, error) {
	req := &authTokenRefreshRequest{RefreshToken: refreshToken}
	var outer tokenRefreshOuter
	if err := c.inner.SyncInvoke(req, nil, &outer); err != nil {
		return nil, err
	}
	return outer.Response, nil
}

// Destroy releases the underlying HTTP client resources.
func (c *PopAccessTokenClient) Destroy() error { return c.inner.Destroy() }
