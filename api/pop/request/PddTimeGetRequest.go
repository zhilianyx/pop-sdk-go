package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTimeGetRequest struct {
	pop.BaseRequest
}

func (r *PddTimeGetRequest) GetType() string { return "pdd.time.get" }

func (r *PddTimeGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
