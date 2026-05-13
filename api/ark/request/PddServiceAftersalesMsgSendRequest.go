package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServiceAftersalesMsgSendRequest struct {
	pop.BaseRequest
	Request *PddServiceAftersalesMsgSendRequestRequest `json:"request,omitempty"`
}

func (r *PddServiceAftersalesMsgSendRequest) GetType() string { return "pdd.service.aftersales.msg.send" }

func (r *PddServiceAftersalesMsgSendRequest) GetPlatform() int { return 1 }

func (r *PddServiceAftersalesMsgSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddServiceAftersalesMsgSendRequestRequest struct {
	ContentParams *string `json:"contentParams,omitempty"`
	Scene *string `json:"scene,omitempty"`
	ServOrderSn *string `json:"servOrderSn,omitempty"`
}
