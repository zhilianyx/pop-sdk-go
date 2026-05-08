package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPngMallStaffPageQueryRequest struct {
	pop.BaseRequest
	Limit *int `json:"limit,omitempty"`
	StartId *int64 `json:"start_id,omitempty"`
}

func (r *PddPngMallStaffPageQueryRequest) GetType() string { return "pdd.png.mall.staff.page.query" }

func (r *PddPngMallStaffPageQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "limit", r.Limit)
	pop.SetParam(m, "start_id", r.StartId)
	return m
}
