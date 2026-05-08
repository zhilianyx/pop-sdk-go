package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMedicineConsultReceiveRequest struct {
	pop.BaseRequest
	ConsultNo *string `json:"consult_no,omitempty"`
	Content *string `json:"content,omitempty"`
	DoctorId *int64 `json:"doctor_id,omitempty"`
	MsgId *string `json:"msg_id,omitempty"`
	ReceiveType *int `json:"receive_type,omitempty"`
}

func (r *PddMedicineConsultReceiveRequest) GetType() string { return "pdd.medicine.consult.receive" }

func (r *PddMedicineConsultReceiveRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "consult_no", r.ConsultNo)
	pop.SetParam(m, "content", r.Content)
	pop.SetParam(m, "doctor_id", r.DoctorId)
	pop.SetParam(m, "msg_id", r.MsgId)
	pop.SetParam(m, "receive_type", r.ReceiveType)
	return m
}
