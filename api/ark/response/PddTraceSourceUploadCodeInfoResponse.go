package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTraceSourceUploadCodeInfoResponse struct {
	pop.PopBaseResponse
	Status *int `json:"status,omitempty"`
}
