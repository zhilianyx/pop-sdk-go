package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallCpsProtocolStatusQueryRequest struct {
	pop.BaseRequest
}

func (r *PddMallCpsProtocolStatusQueryRequest) GetType() string { return "pdd.mall.cps.protocol.status.query" }

func (r *PddMallCpsProtocolStatusQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
