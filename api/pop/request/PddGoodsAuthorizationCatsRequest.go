package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsAuthorizationCatsRequest struct {
	pop.BaseRequest
	ParentCatId *int64 `json:"parent_cat_id,omitempty"`
}

func (r *PddGoodsAuthorizationCatsRequest) GetType() string { return "pdd.goods.authorization.cats" }

func (r *PddGoodsAuthorizationCatsRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "parent_cat_id", r.ParentCatId)
	return m
}
