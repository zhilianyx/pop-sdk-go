package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGoodsUploadImageResponse struct {
	pop.PopBaseResponse
	Response *PddKttGoodsUploadImageResponseResponse `json:"response,omitempty"`
}

type PddKttGoodsUploadImageResponseResponse struct {
	Result *string `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}
