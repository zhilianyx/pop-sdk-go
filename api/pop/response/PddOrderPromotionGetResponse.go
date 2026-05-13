package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderPromotionGetResponse struct {
	pop.PopBaseResponse
	OrderPromotionGetResponse *PddOrderPromotionGetResponseOrderPromotionGetResponse `json:"order_promotion_get_response,omitempty"`
}

type PddOrderPromotionGetResponseOrderPromotionGetResponse struct {
	OrderPromotionList []PddOrderPromotionGetResponseOrderPromotionGetResponseOrderPromotionListItem `json:"order_promotion_list,omitempty"`
}

type PddOrderPromotionGetResponseOrderPromotionGetResponseOrderPromotionListItem struct {
	OrderSn *string `json:"order_sn,omitempty"`
	SellerDiscountDetails []PddOrderPromotionGetResponseOrderPromotionGetResponseOrderPromotionListItemSellerDiscountDetailsItem `json:"seller_discount_details,omitempty"`
}

type PddOrderPromotionGetResponseOrderPromotionGetResponseOrderPromotionListItemSellerDiscountDetailsItem struct {
	Discount *float64 `json:"discount,omitempty"`
	DiscountDesc *string `json:"discount_desc,omitempty"`
}
