package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkUrlShortParseResponse struct {
	pop.PopBaseResponse
	Url *string `json:"url,omitempty"`
}
