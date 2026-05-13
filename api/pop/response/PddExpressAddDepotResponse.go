package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddExpressAddDepotResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *string `json:"open_api_response,omitempty"`
}
