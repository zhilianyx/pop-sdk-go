package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierRbacRoleRelationBindRequest struct {
	pop.BaseRequest
	Request *PddKnockSupplierRbacRoleRelationBindRequestRequest `json:"request,omitempty"`
}

func (r *PddKnockSupplierRbacRoleRelationBindRequest) GetType() string { return "pdd.knock.supplier.rbac.role.relation.bind" }

func (r *PddKnockSupplierRbacRoleRelationBindRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKnockSupplierRbacRoleRelationBindRequestRequest struct {
	FromRoleKey *string `json:"from_role_key,omitempty"`
	ToRoleKey *string `json:"to_role_key,omitempty"`
}
