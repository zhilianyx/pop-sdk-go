package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsFileInfoGetRequest struct {
	pop.BaseRequest
	UrlList []*string `json:"url_list,omitempty"`
}

func (r *PddGoodsFileInfoGetRequest) GetType() string { return "pdd.goods.file.info.get" }

func (r *PddGoodsFileInfoGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "url_list", r.UrlList)
	return m
}
