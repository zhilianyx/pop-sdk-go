package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFlightQueryOrderRelationRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	OrderType *int `json:"order_type,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
}

func (r *PddFlightQueryOrderRelationRequest) GetType() string { return "pdd.flight.query.order.relation" }

func (r *PddFlightQueryOrderRelationRequest) GetPlatform() int { return 1 }

func (r *PddFlightQueryOrderRelationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "order_type", r.OrderType)
	pop.SetParam(m, "request_id", r.RequestId)
	return m
}
