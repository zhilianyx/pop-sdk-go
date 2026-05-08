package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPngPermissionsMallStaffPushApplyRequest struct {
	pop.BaseRequest
	ToMallId *int64 `json:"to_mall_id,omitempty"`
}

func (r *PddPngPermissionsMallStaffPushApplyRequest) GetType() string { return "pdd.png.permissions.mall.staff.push.apply" }

func (r *PddPngPermissionsMallStaffPushApplyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "to_mall_id", r.ToMallId)
	return m
}
