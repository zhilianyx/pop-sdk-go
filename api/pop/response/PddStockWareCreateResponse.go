package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareCreateResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *int `json:"open_api_response,omitempty"`
}
