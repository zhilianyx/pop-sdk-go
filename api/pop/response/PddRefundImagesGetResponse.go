package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddRefundImagesGetResponse struct {
	pop.PopBaseResponse
	Response *PddRefundImagesGetResponseResponse `json:"response,omitempty"`
}

type PddRefundImagesGetResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddRefundImagesGetResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddRefundImagesGetResponseResponseResult struct {
	Images []*string `json:"images,omitempty"`
}
