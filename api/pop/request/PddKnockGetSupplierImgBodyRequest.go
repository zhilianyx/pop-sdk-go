package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockGetSupplierImgBodyRequest struct {
	pop.BaseRequest
	SupplierFileReq *PddKnockGetSupplierImgBodyRequestSupplierFileReq `json:"supplier_file_req,omitempty"`
}

func (r *PddKnockGetSupplierImgBodyRequest) GetType() string { return "pdd.knock.get.supplier.img.body" }

func (r *PddKnockGetSupplierImgBodyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "supplier_file_req", r.SupplierFileReq)
	return m
}

type PddKnockGetSupplierImgBodyRequestSupplierFileReq struct {
	RobotName *string `json:"robot_name,omitempty"`
	Url *string `json:"url,omitempty"`
}
