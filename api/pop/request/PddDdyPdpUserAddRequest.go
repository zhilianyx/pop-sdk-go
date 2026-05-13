package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdyPdpUserAddRequest struct {
	pop.BaseRequest
	HistoryDays *int `json:"history_days,omitempty"`
	RdsId *string `json:"rds_id,omitempty"`
}

func (r *PddDdyPdpUserAddRequest) GetType() string { return "pdd.ddy.pdp.user.add" }

func (r *PddDdyPdpUserAddRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "history_days", r.HistoryDays)
	pop.SetParam(m, "rds_id", r.RdsId)
	return m
}
