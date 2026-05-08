package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDeleteDraftCommitResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *bool `json:"open_api_response,omitempty"`
}
