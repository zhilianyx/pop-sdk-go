package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddStockWareUpdateResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *int64 `json:"open_api_response,omitempty"`
}
