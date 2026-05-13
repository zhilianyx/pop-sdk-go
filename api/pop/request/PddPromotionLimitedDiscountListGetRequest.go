package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPromotionLimitedDiscountListGetRequest struct {
	pop.BaseRequest
	ActivityTypes []*int `json:"activity_types,omitempty"`
	GoodsIdList []*int64 `json:"goods_id_list,omitempty"`
	JustCount *bool `json:"just_count,omitempty"`
	Order *int `json:"order,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StatusList []*int `json:"status_list,omitempty"`
}

func (r *PddPromotionLimitedDiscountListGetRequest) GetType() string { return "pdd.promotion.limited.discount.list.get" }

func (r *PddPromotionLimitedDiscountListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "activity_types", r.ActivityTypes)
	pop.SetParam(m, "goods_id_list", r.GoodsIdList)
	pop.SetParam(m, "just_count", r.JustCount)
	pop.SetParam(m, "order", r.Order)
	pop.SetParam(m, "page_no", r.PageNo)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "status_list", r.StatusList)
	return m
}
