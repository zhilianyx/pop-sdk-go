package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseGoodsCreateRequest struct {
	pop.BaseRequest
	Request *PddKttPurchaseGoodsCreateRequestRequest `json:"request,omitempty"`
}

func (r *PddKttPurchaseGoodsCreateRequest) GetType() string { return "pdd.ktt.purchase.goods.create" }

func (r *PddKttPurchaseGoodsCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKttPurchaseGoodsCreateRequestRequest struct {
	GoodsCreateInfo *PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfo `json:"goods_create_info,omitempty"`
}

type PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfo struct {
	CatId *int `json:"cat_id,omitempty"`
	DetailGallery []*string `json:"detail_gallery,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPropertyInfo []PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfoGoodsPropertyInfoItem `json:"goods_property_info,omitempty"`
	RelateBrandSn *string `json:"relate_brand_sn,omitempty"`
	SkuList []PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfoSkuListItem `json:"sku_list,omitempty"`
	VideoUrls []*string `json:"video_urls,omitempty"`
}

type PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfoGoodsPropertyInfoItem struct {
	Name *string `json:"name,omitempty"`
	Values []*string `json:"values,omitempty"`
}

type PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfoSkuListItem struct {
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	Price *int64 `json:"price,omitempty"`
	QuantityType *int `json:"quantity_type,omitempty"`
	SpecList []PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfoSkuListItemSpecListItem `json:"spec_list,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
	TotalQuantity *int64 `json:"total_quantity,omitempty"`
}

type PddKttPurchaseGoodsCreateRequestRequestGoodsCreateInfoSkuListItemSpecListItem struct {
	Name *string `json:"name,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
}
