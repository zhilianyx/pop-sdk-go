package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoStoreUpdatePostNopoiResponse struct {
	pop.PopBaseResponse
	Res any `json:"res,omitempty"`
}
