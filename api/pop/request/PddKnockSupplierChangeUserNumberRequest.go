package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierChangeUserNumberRequest struct {
	pop.BaseRequest
	SupplierChangeUserNumberRequest *PddKnockSupplierChangeUserNumberRequestSupplierChangeUserNumberRequest `json:"supplier_change_user_number_request,omitempty"`
}

func (r *PddKnockSupplierChangeUserNumberRequest) GetType() string { return "pdd.knock.supplier.change.user.number" }

func (r *PddKnockSupplierChangeUserNumberRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "supplier_change_user_number_request", r.SupplierChangeUserNumberRequest)
	return m
}

type PddKnockSupplierChangeUserNumberRequestSupplierChangeUserNumberRequest struct {
	NewUserNumber *string `json:"new_user_number,omitempty"`
	OldUserNumber *string `json:"old_user_number,omitempty"`
}
