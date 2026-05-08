package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareWarehouseQueryResponse struct {
	pop.PopBaseResponse
	Result *PddStockWareWarehouseQueryResponseResult `json:"result,omitempty"`
}

type PddStockWareWarehouseQueryResponseResult struct {
	Total *int64 `json:"total,omitempty"`
}

type PddStockWareWarehouseQueryResponseResultWareSnWarehouseInfoValueItem struct {
	Quantity *int64 `json:"quantity,omitempty"`
	WarehouseName *string `json:"warehouse_name,omitempty"`
	WarehouseSn *string `json:"warehouse_sn,omitempty"`
}
