package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCatsGetRequest struct {
	pop.BaseRequest
	ParentCatId *int64 `json:"parent_cat_id,omitempty"`
}

func (r *PddGoodsCatsGetRequest) GetType() string { return "pdd.goods.cats.get" }

func (r *PddGoodsCatsGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "parent_cat_id", r.ParentCatId)
	return m
}
