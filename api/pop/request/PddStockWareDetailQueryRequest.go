package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareDetailQueryRequest struct {
	pop.BaseRequest
	WareId *int64 `json:"ware_id,omitempty"`
}

func (r *PddStockWareDetailQueryRequest) GetType() string { return "pdd.stock.ware.detail.query" }

func (r *PddStockWareDetailQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ware_id", r.WareId)
	return m
}
