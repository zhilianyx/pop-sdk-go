package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderPromiseInfoGetRequest struct {
	pop.BaseRequest
	PromiseId *int64 `json:"promise_id,omitempty"`
}

func (r *PddOrderPromiseInfoGetRequest) GetType() string { return "pdd.order.promise.info.get" }

func (r *PddOrderPromiseInfoGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "promise_id", r.PromiseId)
	return m
}
