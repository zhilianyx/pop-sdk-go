package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGoodsQueryListRequest struct {
	pop.BaseRequest
	ActivityNo *string `json:"activity_no,omitempty"`
	Page *int `json:"page,omitempty"`
	Size *int `json:"size,omitempty"`
	UpdateTimeEnd *int64 `json:"update_time_end,omitempty"`
	UpdateTimeStart *int64 `json:"update_time_start,omitempty"`
	CreateTimeEnd *int64 `json:"create_time_end,omitempty"`
	CreateTimeStart *int64 `json:"create_time_start,omitempty"`
}

func (r *PddKttGoodsQueryListRequest) GetType() string { return "pdd.ktt.goods.query.list" }

func (r *PddKttGoodsQueryListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "activity_no", r.ActivityNo)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "size", r.Size)
	pop.SetParam(m, "update_time_end", r.UpdateTimeEnd)
	pop.SetParam(m, "update_time_start", r.UpdateTimeStart)
	pop.SetParam(m, "create_time_end", r.CreateTimeEnd)
	pop.SetParam(m, "create_time_start", r.CreateTimeStart)
	return m
}
