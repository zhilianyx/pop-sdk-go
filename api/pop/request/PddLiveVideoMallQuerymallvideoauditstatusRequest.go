package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLiveVideoMallQuerymallvideoauditstatusRequest struct {
	pop.BaseRequest
	Request *PddLiveVideoMallQuerymallvideoauditstatusRequestRequest `json:"request,omitempty"`
}

func (r *PddLiveVideoMallQuerymallvideoauditstatusRequest) GetType() string { return "pdd.live.video.mall.querymallvideoauditstatus" }

func (r *PddLiveVideoMallQuerymallvideoauditstatusRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLiveVideoMallQuerymallvideoauditstatusRequestRequest struct {
	FeedId *string `json:"feedId,omitempty"`
}
