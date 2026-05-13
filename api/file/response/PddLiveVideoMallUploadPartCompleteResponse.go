package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLiveVideoMallUploadPartCompleteResponse struct {
	pop.PopBaseResponse
	Response *PddLiveVideoMallUploadPartCompleteResponseResponse `json:"response,omitempty"`
}

type PddLiveVideoMallUploadPartCompleteResponseResponse struct {
	VideoId *string `json:"video_id,omitempty"`
}
