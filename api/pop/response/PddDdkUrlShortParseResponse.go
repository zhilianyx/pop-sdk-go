package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkUrlShortParseResponse struct {
	pop.PopBaseResponse
	Url *string `json:"url,omitempty"`
}
