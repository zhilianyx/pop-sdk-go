package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsMaterialQueryRequest struct {
	pop.BaseRequest
	GoodsIdList []*int64 `json:"goods_id_list,omitempty"`
	TypeList []*int64 `json:"type_list,omitempty"`
}

func (r *PddGoodsMaterialQueryRequest) GetType() string { return "pdd.goods.material.query" }

func (r *PddGoodsMaterialQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id_list", r.GoodsIdList)
	pop.SetParam(m, "type_list", r.TypeList)
	return m
}
