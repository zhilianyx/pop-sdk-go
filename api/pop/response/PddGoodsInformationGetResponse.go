package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsInformationGetResponse struct {
	pop.PopBaseResponse
	GoodsInfoGetResponse *PddGoodsInformationGetResponseGoodsInfoGetResponse `json:"goods_info_get_response,omitempty"`
}

type PddGoodsInformationGetResponseGoodsInfoGetResponse struct {
	GoodsInfo *PddGoodsInformationGetResponseGoodsInfoGetResponseGoodsInfo `json:"goods_info,omitempty"`
}

type PddGoodsInformationGetResponseGoodsInfoGetResponseGoodsInfo struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsSn *string `json:"goods_sn,omitempty"`
	GoodsType *int `json:"goods_type,omitempty"`
	GoodsCategory *string `json:"goods_category,omitempty"`
	LastCategory *string `json:"last_category,omitempty"`
	IsRefundable *int `json:"is_refundable,omitempty"`
	ShipmentLimitSecond *int64 `json:"shipment_limit_second,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	ImageUrl *string `json:"image_url,omitempty"`
	GoodsQuantity *int `json:"goods_quantity,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	SecondHand *int `json:"second_hand,omitempty"`
	GroupRequiredCustomerNum *int64 `json:"group_required_customer_num,omitempty"`
	SkuList []PddGoodsInformationGetResponseGoodsInfoGetResponseGoodsInfoSkuListItem `json:"sku_list,omitempty"`
}

type PddGoodsInformationGetResponseGoodsInfoGetResponseGoodsInfoSkuListItem struct {
	Spec *string `json:"spec,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SkuQuantity *int64 `json:"sku_quantity,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	SkuImg *string `json:"sku_img,omitempty"`
	GroupPrice *string `json:"group_price,omitempty"`
	SinglePrice *string `json:"single_price,omitempty"`
	IsSkuOnsale *int `json:"is_sku_onsale,omitempty"`
}
