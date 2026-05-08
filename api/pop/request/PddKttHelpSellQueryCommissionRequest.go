package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttHelpSellQueryCommissionRequest struct {
	pop.BaseRequest
	ParentOrderSnList []*string `json:"parent_order_sn_list,omitempty"`
}

func (r *PddKttHelpSellQueryCommissionRequest) GetType() string { return "pdd.ktt.help.sell.query.commission" }

func (r *PddKttHelpSellQueryCommissionRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "parent_order_sn_list", r.ParentOrderSnList)
	return m
}
