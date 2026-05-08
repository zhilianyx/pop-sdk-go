package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareInfoListRequest struct {
	pop.BaseRequest
	WareSnList []*string `json:"ware_sn_list,omitempty"`
}

func (r *PddStockWareInfoListRequest) GetType() string { return "pdd.stock.ware.info.list" }

func (r *PddStockWareInfoListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ware_sn_list", r.WareSnList)
	return m
}
