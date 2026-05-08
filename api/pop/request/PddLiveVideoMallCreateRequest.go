package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLiveVideoMallCreateRequest struct {
	pop.BaseRequest
	Request *PddLiveVideoMallCreateRequestRequest `json:"request,omitempty"`
}

func (r *PddLiveVideoMallCreateRequest) GetType() string { return "pdd.live.video.mall.create" }

func (r *PddLiveVideoMallCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLiveVideoMallCreateRequestRequest struct {
	Cover *string `json:"cover,omitempty"`
	Desc *string `json:"desc,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	Vid *string `json:"vid,omitempty"`
}
