package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMedicineConsultReceiveResponse struct {
	pop.PopBaseResponse
	MedicineConsultReceiveResponse *PddMedicineConsultReceiveResponseMedicineConsultReceiveResponse `json:"medicine_consult_receive_response,omitempty"`
}

type PddMedicineConsultReceiveResponseMedicineConsultReceiveResponse struct {
	Success *bool `json:"success,omitempty"`
}
