package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareMoveResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *int64 `json:"open_api_response,omitempty"`
}
