package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareMoveRequest struct {
	pop.BaseRequest
	StockMoveOrderActionDto *PddStockWareMoveRequestStockMoveOrderActionDto `json:"stock_move_order_action_dto,omitempty"`
	StockMoveRecordActionDtoList []PddStockWareMoveRequestStockMoveRecordActionDtoListItem `json:"stock_move_record_action_dto_list,omitempty"`
}

func (r *PddStockWareMoveRequest) GetType() string { return "pdd.stock.ware.move" }

func (r *PddStockWareMoveRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "stock_move_order_action_dto", r.StockMoveOrderActionDto)
	pop.SetParam(m, "stock_move_record_action_dto_list", r.StockMoveRecordActionDtoList)
	return m
}

type PddStockWareMoveRequestStockMoveOrderActionDto struct {
	MoveDirection *int `json:"move_direction,omitempty"`
	OrderNote *string `json:"order_note,omitempty"`
	BusinessType *int `json:"business_type,omitempty"`
	WarehouseSn *string `json:"warehouse_sn,omitempty"`
	MoveTime *int64 `json:"move_time,omitempty"`
	MoveOrderSn *string `json:"move_order_sn,omitempty"`
}

type PddStockWareMoveRequestStockMoveRecordActionDtoListItem struct {
	Note *string `json:"note,omitempty"`
	MoveNum *int64 `json:"move_num,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
}
