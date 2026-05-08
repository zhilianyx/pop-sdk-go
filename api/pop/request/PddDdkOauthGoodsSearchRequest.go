package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthGoodsSearchRequest struct {
	pop.BaseRequest
	ActivityTags []*int `json:"activity_tags,omitempty"`
	BlockCatPackages []*int `json:"block_cat_packages,omitempty"`
	BlockCats []*int `json:"block_cats,omitempty"`
	CatId *int64 `json:"cat_id,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	ForceAuthDuoId *bool `json:"force_auth_duo_id,omitempty"`
	GoodsImgType *int `json:"goods_img_type,omitempty"`
	GoodsSignList []*string `json:"goods_sign_list,omitempty"`
	IsBrandGoods *bool `json:"is_brand_goods,omitempty"`
	Keyword *string `json:"keyword,omitempty"`
	ListId *string `json:"list_id,omitempty"`
	MerchantType *int `json:"merchant_type,omitempty"`
	MerchantTypeList []*int `json:"merchant_type_list,omitempty"`
	OptId *int64 `json:"opt_id,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	Pid *string `json:"pid,omitempty"`
	RangeList []PddDdkOauthGoodsSearchRequestRangeListItem `json:"range_list,omitempty"`
	SortType *int `json:"sort_type,omitempty"`
	UseCustomized *bool `json:"use_customized,omitempty"`
	WithCoupon *bool `json:"with_coupon,omitempty"`
}

func (r *PddDdkOauthGoodsSearchRequest) GetType() string { return "pdd.ddk.oauth.goods.search" }

func (r *PddDdkOauthGoodsSearchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "activity_tags", r.ActivityTags)
	pop.SetParam(m, "block_cat_packages", r.BlockCatPackages)
	pop.SetParam(m, "block_cats", r.BlockCats)
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "force_auth_duo_id", r.ForceAuthDuoId)
	pop.SetParam(m, "goods_img_type", r.GoodsImgType)
	pop.SetParam(m, "goods_sign_list", r.GoodsSignList)
	pop.SetParam(m, "is_brand_goods", r.IsBrandGoods)
	pop.SetParam(m, "keyword", r.Keyword)
	pop.SetParam(m, "list_id", r.ListId)
	pop.SetParam(m, "merchant_type", r.MerchantType)
	pop.SetParam(m, "merchant_type_list", r.MerchantTypeList)
	pop.SetParam(m, "opt_id", r.OptId)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "pid", r.Pid)
	pop.SetParam(m, "range_list", r.RangeList)
	pop.SetParam(m, "sort_type", r.SortType)
	pop.SetParam(m, "use_customized", r.UseCustomized)
	pop.SetParam(m, "with_coupon", r.WithCoupon)
	return m
}

type PddDdkOauthGoodsSearchRequestRangeListItem struct {
	RangeFrom *int64 `json:"range_from,omitempty"`
	RangeId *int `json:"range_id,omitempty"`
	RangeTo *int64 `json:"range_to,omitempty"`
}
