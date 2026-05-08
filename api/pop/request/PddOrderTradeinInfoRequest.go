package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderTradeinInfoRequest struct {
	pop.BaseRequest
	OrderSnList []*string `json:"order_sn_list,omitempty"`
}

func (r *PddOrderTradeinInfoRequest) GetType() string { return "pdd.order.tradein.info" }

func (r *PddOrderTradeinInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn_list", r.OrderSnList)
	return m
}
