package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierManageAdminRequest struct {
	pop.BaseRequest
	SupplierManageAdminReq *PddKnockSupplierManageAdminRequestSupplierManageAdminReq `json:"supplier_manage_admin_req,omitempty"`
}

func (r *PddKnockSupplierManageAdminRequest) GetType() string { return "pdd.knock.supplier.manage.admin" }

func (r *PddKnockSupplierManageAdminRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "supplier_manage_admin_req", r.SupplierManageAdminReq)
	return m
}

type PddKnockSupplierManageAdminRequestSupplierManageAdminReq struct {
	AdminOption *string `json:"admin_option,omitempty"`
}
