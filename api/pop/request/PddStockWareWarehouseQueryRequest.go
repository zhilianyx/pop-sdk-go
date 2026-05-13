package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddStockWareWarehouseQueryRequest struct {
	pop.BaseRequest
	Request *PddStockWareWarehouseQueryRequestRequest `json:"request,omitempty"`
}

func (r *PddStockWareWarehouseQueryRequest) GetType() string { return "pdd.stock.ware.warehouse.query" }

func (r *PddStockWareWarehouseQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddStockWareWarehouseQueryRequestRequest struct {
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	WareSnList []*string `json:"ware_sn_list,omitempty"`
}
