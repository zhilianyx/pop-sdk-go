package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLiveVideoMallCreateResponse struct {
	pop.PopBaseResponse
	Response *PddLiveVideoMallCreateResponseResponse `json:"response,omitempty"`
}

type PddLiveVideoMallCreateResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddLiveVideoMallCreateResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLiveVideoMallCreateResponseResponseResult struct {
	VideoId *string `json:"video_id,omitempty"`
}
