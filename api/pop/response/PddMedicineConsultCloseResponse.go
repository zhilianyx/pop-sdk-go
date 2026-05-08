package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMedicineConsultCloseResponse struct {
	pop.PopBaseResponse
	MedicineConsultCloseResponse *PddMedicineConsultCloseResponseMedicineConsultCloseResponse `json:"medicine_consult_close_response,omitempty"`
}

type PddMedicineConsultCloseResponseMedicineConsultCloseResponse struct {
	Success *bool `json:"success,omitempty"`
}
