package pop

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
