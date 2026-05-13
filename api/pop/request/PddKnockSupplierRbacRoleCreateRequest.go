package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierRbacRoleCreateRequest struct {
	pop.BaseRequest
	Request *PddKnockSupplierRbacRoleCreateRequestRequest `json:"request,omitempty"`
}

func (r *PddKnockSupplierRbacRoleCreateRequest) GetType() string { return "pdd.knock.supplier.rbac.role.create" }

func (r *PddKnockSupplierRbacRoleCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKnockSupplierRbacRoleCreateRequestRequest struct {
	OrgNumber *string `json:"org_number,omitempty"`
}
