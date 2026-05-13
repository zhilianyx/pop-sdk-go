package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTraceSourceUploadCodeInfoResponse struct {
	pop.PopBaseResponse
	Status *int `json:"status,omitempty"`
}
