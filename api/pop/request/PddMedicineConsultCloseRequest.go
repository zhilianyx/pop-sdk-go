package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMedicineConsultCloseRequest struct {
	pop.BaseRequest
	ConsultNo *string `json:"consult_no,omitempty"`
	Reason *string `json:"reason,omitempty"`
}

func (r *PddMedicineConsultCloseRequest) GetType() string { return "pdd.medicine.consult.close" }

func (r *PddMedicineConsultCloseRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "consult_no", r.ConsultNo)
	pop.SetParam(m, "reason", r.Reason)
	return m
}
