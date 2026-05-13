package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPngMallStaffBatchSycnRequest struct {
	pop.BaseRequest
	StaffIds []*int64 `json:"staff_ids,omitempty"`
	ToMallId *int64 `json:"to_mall_id,omitempty"`
}

func (r *PddPngMallStaffBatchSycnRequest) GetType() string { return "pdd.png.mall.staff.batch.sycn" }

func (r *PddPngMallStaffBatchSycnRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "staff_ids", r.StaffIds)
	pop.SetParam(m, "to_mall_id", r.ToMallId)
	return m
}
