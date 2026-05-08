package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudMallInfoGetRequest struct {
	pop.BaseRequest
	MallId *int64 `json:"mall_id,omitempty"`
}

func (r *PddCloudMallInfoGetRequest) GetType() string { return "pdd.cloud.mall.info.get" }

func (r *PddCloudMallInfoGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudMallInfoGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "mall_id", r.MallId)
	return m
}
