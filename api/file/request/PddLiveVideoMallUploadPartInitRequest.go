package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLiveVideoMallUploadPartInitRequest struct {
	pop.BaseRequest
	ContentType *string `json:"content_type,omitempty"`
}

func (r *PddLiveVideoMallUploadPartInitRequest) GetType() string { return "pdd.live.video.mall.upload.part.init" }

func (r *PddLiveVideoMallUploadPartInitRequest) GetPlatform() int { return 2 }

func (r *PddLiveVideoMallUploadPartInitRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "content_type", r.ContentType)
	return m
}
