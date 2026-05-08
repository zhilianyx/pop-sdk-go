package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPngPermissionsMallStaffPushConfirmResponse struct {
	pop.PopBaseResponse
	StaffPushConfirmResponse *PddPngPermissionsMallStaffPushConfirmResponseStaffPushConfirmResponse `json:"staff_push_confirm_response,omitempty"`
}

type PddPngPermissionsMallStaffPushConfirmResponseStaffPushConfirmResponse struct {
	ApplyStatus *int `json:"apply_status,omitempty"`
}
