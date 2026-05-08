package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierRbacRoleInfoQueryRequest struct {
	pop.BaseRequest
	Request *PddKnockSupplierRbacRoleInfoQueryRequestRequest `json:"request,omitempty"`
}

func (r *PddKnockSupplierRbacRoleInfoQueryRequest) GetType() string { return "pdd.knock.supplier.rbac.role.info.query" }

func (r *PddKnockSupplierRbacRoleInfoQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKnockSupplierRbacRoleInfoQueryRequestRequest struct {
	OrgNumber *string `json:"org_number,omitempty"`
	RoleKey *string `json:"role_key,omitempty"`
	QueryRoleKeyInfoEnum *string `json:"query_role_key_info_enum,omitempty"`
}
