package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudIsvPageCodeRequest struct {
	pop.BaseRequest
	HttpReferer *string `json:"httpReferer,omitempty"`
	MallIdList []*string `json:"mallIdList,omitempty"`
	UserId *string `json:"userId,omitempty"`
}

func (r *PddCloudIsvPageCodeRequest) GetType() string { return "pdd.cloud.isv.page.code" }

func (r *PddCloudIsvPageCodeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "httpReferer", r.HttpReferer)
	pop.SetParam(m, "mallIdList", r.MallIdList)
	pop.SetParam(m, "userId", r.UserId)
	return m
}
