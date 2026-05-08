package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGroupUploadImageResponse struct {
	pop.PopBaseResponse
	Response *PddKttGroupUploadImageResponseResponse `json:"response,omitempty"`
}

type PddKttGroupUploadImageResponseResponse struct {
	Result *string `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}
