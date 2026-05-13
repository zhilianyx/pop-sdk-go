package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLiveVideoMallUploadPartInitResponse struct {
	pop.PopBaseResponse
	Response *PddLiveVideoMallUploadPartInitResponseResponse `json:"response,omitempty"`
}

type PddLiveVideoMallUploadPartInitResponseResponse struct {
	UploadSign *string `json:"upload_sign,omitempty"`
}
