package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOpenMsgServiceSendExpressMsgResponse struct {
	pop.PopBaseResponse
	BizId *string `json:"biz_id,omitempty"`
	Code *int `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}
