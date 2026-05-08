package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareListRequest struct {
	pop.BaseRequest
	Id *int64 `json:"id,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareType *int `json:"ware_type,omitempty"`
	Page *int `json:"page,omitempty"`
	Size *int `json:"size,omitempty"`
}

func (r *PddStockWareListRequest) GetType() string { return "pdd.stock.ware.list" }

func (r *PddStockWareListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "id", r.Id)
	pop.SetParam(m, "ware_sn", r.WareSn)
	pop.SetParam(m, "ware_name", r.WareName)
	pop.SetParam(m, "ware_type", r.WareType)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "size", r.Size)
	return m
}
