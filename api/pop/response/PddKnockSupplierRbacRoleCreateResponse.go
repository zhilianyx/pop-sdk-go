package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierRbacRoleCreateResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Success *bool `json:"success,omitempty"`
	Result *PddKnockSupplierRbacRoleCreateResponseResult `json:"result,omitempty"`
}

type PddKnockSupplierRbacRoleCreateResponseResult struct {
	RoleKey *string `json:"roleKey,omitempty"`
}
