package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPopMallBindTokenGetResponse struct {
	pop.PopBaseResponse
	PopAuthTokenCreateResponse *PddPopMallBindTokenGetResponsePopAuthTokenCreateResponse `json:"pop_auth_token_create_response,omitempty"`
}

type PddPopMallBindTokenGetResponsePopAuthTokenCreateResponse struct {
	AccessToken *string `json:"access_token,omitempty"`
	ExpiresAt *int64 `json:"expires_at,omitempty"`
	ExpiresIn *int `json:"expires_in,omitempty"`
	OwnerId *string `json:"owner_id,omitempty"`
	OwnerName *string `json:"owner_name,omitempty"`
	R1ExpiresAt *int64 `json:"r1_expires_at,omitempty"`
	R1ExpiresIn *int `json:"r1_expires_in,omitempty"`
	R2ExpiresAt *int64 `json:"r2_expires_at,omitempty"`
	R2ExpiresIn *int `json:"r2_expires_in,omitempty"`
	RefreshToken *string `json:"refresh_token,omitempty"`
	RefreshTokenExpiresAt *int64 `json:"refresh_token_expires_at,omitempty"`
	RefreshTokenExpiresIn *int `json:"refresh_token_expires_in,omitempty"`
	Scope []*string `json:"scope,omitempty"`
	W1ExpiresAt *int64 `json:"w1_expires_at,omitempty"`
	W1ExpiresIn *int `json:"w1_expires_in,omitempty"`
	W2ExpiresAt *int64 `json:"w2_expires_at,omitempty"`
	W2ExpiresIn *int `json:"w2_expires_in,omitempty"`
}
