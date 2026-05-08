package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPngPermissionsMallStaffPushApplyResponse struct {
	pop.PopBaseResponse
	StaffPushApplyResponse *PddPngPermissionsMallStaffPushApplyResponseStaffPushApplyResponse `json:"staff_push_apply_response,omitempty"`
}

type PddPngPermissionsMallStaffPushApplyResponseStaffPushApplyResponse struct {
	ApplyStatus *int `json:"apply_status,omitempty"`
}
