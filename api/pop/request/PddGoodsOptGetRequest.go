package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsOptGetRequest struct {
	pop.BaseRequest
	ParentOptId *int `json:"parent_opt_id,omitempty"`
}

func (r *PddGoodsOptGetRequest) GetType() string { return "pdd.goods.opt.get" }

func (r *PddGoodsOptGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "parent_opt_id", r.ParentOptId)
	return m
}
