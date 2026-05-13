package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderReviewInfoRequest struct {
	pop.BaseRequest
	OrderList []PddOrderReviewInfoRequestOrderListItem `json:"order_list,omitempty"`
}

func (r *PddOrderReviewInfoRequest) GetType() string { return "pdd.order.review.info" }

func (r *PddOrderReviewInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_list", r.OrderList)
	return m
}

type PddOrderReviewInfoRequestOrderListItem struct {
	OrderSn *string `json:"order_sn,omitempty"`
}
