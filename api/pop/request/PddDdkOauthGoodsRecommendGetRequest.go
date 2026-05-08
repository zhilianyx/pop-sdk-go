package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthGoodsRecommendGetRequest struct {
	pop.BaseRequest
	ActivityTags []*int `json:"activity_tags,omitempty"`
	CatId *int64 `json:"cat_id,omitempty"`
	ChannelType *int `json:"channel_type,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	ForceAuthDuoId *bool `json:"force_auth_duo_id,omitempty"`
	GoodsImgType *int `json:"goods_img_type,omitempty"`
	GoodsSignList []*string `json:"goods_sign_list,omitempty"`
	Limit *int `json:"limit,omitempty"`
	ListId *string `json:"list_id,omitempty"`
	Offset *int `json:"offset,omitempty"`
	Pid *string `json:"pid,omitempty"`
}

func (r *PddDdkOauthGoodsRecommendGetRequest) GetType() string { return "pdd.ddk.oauth.goods.recommend.get" }

func (r *PddDdkOauthGoodsRecommendGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "activity_tags", r.ActivityTags)
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "channel_type", r.ChannelType)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "force_auth_duo_id", r.ForceAuthDuoId)
	pop.SetParam(m, "goods_img_type", r.GoodsImgType)
	pop.SetParam(m, "goods_sign_list", r.GoodsSignList)
	pop.SetParam(m, "limit", r.Limit)
	pop.SetParam(m, "list_id", r.ListId)
	pop.SetParam(m, "offset", r.Offset)
	pop.SetParam(m, "pid", r.Pid)
	return m
}
