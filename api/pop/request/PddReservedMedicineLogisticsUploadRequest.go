package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddReservedMedicineLogisticsUploadRequest struct {
	pop.BaseRequest
	Request *PddReservedMedicineLogisticsUploadRequestRequest `json:"request,omitempty"`
}

func (r *PddReservedMedicineLogisticsUploadRequest) GetType() string { return "pdd.reserved.medicine.logistics.upload" }

func (r *PddReservedMedicineLogisticsUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddReservedMedicineLogisticsUploadRequestRequest struct {
	LogisticsCompanyId *int64 `json:"logistics_company_id,omitempty"`
	LogisticsSn *string `json:"logistics_sn,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
