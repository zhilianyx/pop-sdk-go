package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkGoodsPromotionRightAuthRequest struct {
	pop.BaseRequest
	DemoUrl *string `json:"demo_url,omitempty"`
	DuoId *int64 `json:"duo_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MallCertificateUrl []*string `json:"mall_certificate_url,omitempty"`
	PromotionCodeUrl *string `json:"promotion_code_url,omitempty"`
	PromotionEndTime *int64 `json:"promotion_end_time,omitempty"`
	PromotionStartTime *int64 `json:"promotion_start_time,omitempty"`
	ThumbPicUrl []*string `json:"thumb_pic_url,omitempty"`
}

func (r *PddDdkGoodsPromotionRightAuthRequest) GetType() string { return "pdd.ddk.goods.promotion.right.auth" }

func (r *PddDdkGoodsPromotionRightAuthRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "demo_url", r.DemoUrl)
	pop.SetParam(m, "duo_id", r.DuoId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "mall_certificate_url", r.MallCertificateUrl)
	pop.SetParam(m, "promotion_code_url", r.PromotionCodeUrl)
	pop.SetParam(m, "promotion_end_time", r.PromotionEndTime)
	pop.SetParam(m, "promotion_start_time", r.PromotionStartTime)
	pop.SetParam(m, "thumb_pic_url", r.ThumbPicUrl)
	return m
}
