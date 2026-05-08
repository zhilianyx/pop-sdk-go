package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierRbacRoleMembersSyncRequest struct {
	pop.BaseRequest
	Request *PddKnockSupplierRbacRoleMembersSyncRequestRequest `json:"request,omitempty"`
}

func (r *PddKnockSupplierRbacRoleMembersSyncRequest) GetType() string { return "pdd.knock.supplier.rbac.role.members.sync" }

func (r *PddKnockSupplierRbacRoleMembersSyncRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKnockSupplierRbacRoleMembersSyncRequestRequest struct {
	ModifyActionEnum *string `json:"modify_action_enum,omitempty"`
	RoleKey *string `json:"role_key,omitempty"`
	UserNumbers []*string `json:"user_numbers,omitempty"`
}
