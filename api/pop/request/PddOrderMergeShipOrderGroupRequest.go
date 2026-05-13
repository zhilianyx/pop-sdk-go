package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderMergeShipOrderGroupRequest struct {
	pop.BaseRequest
	OrderList []PddOrderMergeShipOrderGroupRequestOrderListItem `json:"order_list,omitempty"`
}

func (r *PddOrderMergeShipOrderGroupRequest) GetType() string { return "pdd.order.merge.ship.order.group" }

func (r *PddOrderMergeShipOrderGroupRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_list", r.OrderList)
	return m
}

type PddOrderMergeShipOrderGroupRequestOrderListItem struct {
	OrderSn *string `json:"order_sn,omitempty"`
}
