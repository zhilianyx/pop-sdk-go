package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddStockWareDeleteRequest struct {
	pop.BaseRequest
	WareId *int64 `json:"ware_id,omitempty"`
}

func (r *PddStockWareDeleteRequest) GetType() string { return "pdd.stock.ware.delete" }

func (r *PddStockWareDeleteRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ware_id", r.WareId)
	return m
}
