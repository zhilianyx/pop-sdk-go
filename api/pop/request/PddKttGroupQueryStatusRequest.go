package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGroupQueryStatusRequest struct {
	pop.BaseRequest
	ActivityNo *string `json:"activity_no,omitempty"`
}

func (r *PddKttGroupQueryStatusRequest) GetType() string { return "pdd.ktt.group.query.status" }

func (r *PddKttGroupQueryStatusRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "activity_no", r.ActivityNo)
	return m
}
