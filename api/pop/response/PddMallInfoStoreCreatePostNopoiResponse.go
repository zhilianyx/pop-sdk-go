package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallInfoStoreCreatePostNopoiResponse struct {
	pop.PopBaseResponse
	Res any `json:"res,omitempty"`
}
