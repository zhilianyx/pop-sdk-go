package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPngPermissionsMallStaffPushConfirmRequest struct {
	pop.BaseRequest
	FromMallId *int64 `json:"from_mall_id,omitempty"`
}

func (r *PddPngPermissionsMallStaffPushConfirmRequest) GetType() string { return "pdd.png.permissions.mall.staff.push.confirm" }

func (r *PddPngPermissionsMallStaffPushConfirmRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "from_mall_id", r.FromMallId)
	return m
}
