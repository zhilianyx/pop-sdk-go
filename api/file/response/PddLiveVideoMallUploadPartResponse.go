package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLiveVideoMallUploadPartResponse struct {
	pop.PopBaseResponse
	Response *PddLiveVideoMallUploadPartResponseResponse `json:"response,omitempty"`
}

type PddLiveVideoMallUploadPartResponseResponse struct {
	UploadedPartNum *int `json:"uploaded_part_num,omitempty"`
}
