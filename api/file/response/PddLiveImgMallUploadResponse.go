package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLiveImgMallUploadResponse struct {
	pop.PopBaseResponse
	Response *PddLiveImgMallUploadResponseResponse `json:"response,omitempty"`
}

type PddLiveImgMallUploadResponseResponse struct {
	Url *string `json:"url,omitempty"`
}
