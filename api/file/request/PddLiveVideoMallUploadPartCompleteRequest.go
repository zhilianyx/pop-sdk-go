package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLiveVideoMallUploadPartCompleteRequest struct {
	pop.BaseRequest
	UploadSign *string `json:"upload_sign,omitempty"`
}

func (r *PddLiveVideoMallUploadPartCompleteRequest) GetType() string { return "pdd.live.video.mall.upload.part.complete" }

func (r *PddLiveVideoMallUploadPartCompleteRequest) GetPlatform() int { return 2 }

func (r *PddLiveVideoMallUploadPartCompleteRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "upload_sign", r.UploadSign)
	return m
}
