package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareSkuUpdateResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *bool `json:"open_api_response,omitempty"`
}
