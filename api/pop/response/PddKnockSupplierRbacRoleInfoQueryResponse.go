package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierRbacRoleInfoQueryResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockSupplierRbacRoleInfoQueryResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSupplierRbacRoleInfoQueryResponseResult struct {
}

type PddKnockSupplierRbacRoleInfoQueryResponseResultRoleKeyInfoMapValue struct {
	BoundRoleKey *string `json:"bound_role_key,omitempty"`
	ContainUserNumbers []*string `json:"contain_user_numbers,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
	RoleKey *string `json:"role_key,omitempty"`
}
