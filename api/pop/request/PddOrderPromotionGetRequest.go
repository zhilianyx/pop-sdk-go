package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderPromotionGetRequest struct {
	pop.BaseRequest
	OrderSnList []*string `json:"order_sn_list,omitempty"`
}

func (r *PddOrderPromotionGetRequest) GetType() string { return "pdd.order.promotion.get" }

func (r *PddOrderPromotionGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn_list", r.OrderSnList)
	return m
}
