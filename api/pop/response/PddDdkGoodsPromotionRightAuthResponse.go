package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkGoodsPromotionRightAuthResponse struct {
	pop.PopBaseResponse
	GoodsPromotionRightAuthResponse *PddDdkGoodsPromotionRightAuthResponseGoodsPromotionRightAuthResponse `json:"goods_promotion_right_auth_response,omitempty"`
}

type PddDdkGoodsPromotionRightAuthResponseGoodsPromotionRightAuthResponse struct {
	Reason *string `json:"reason,omitempty"`
	Result *bool `json:"result,omitempty"`
}
