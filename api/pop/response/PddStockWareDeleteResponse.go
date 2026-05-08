package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareDeleteResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *bool `json:"open_api_response,omitempty"`
}
