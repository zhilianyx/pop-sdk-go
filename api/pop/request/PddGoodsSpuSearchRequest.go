package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSpuSearchRequest struct {
	pop.BaseRequest
	CatId *int64 `json:"cat_id,omitempty"`
	KeyProp []PddGoodsSpuSearchRequestKeyPropItem `json:"key_prop,omitempty"`
	SpuName *string `json:"spu_name,omitempty"`
}

func (r *PddGoodsSpuSearchRequest) GetType() string { return "pdd.goods.spu.search" }

func (r *PddGoodsSpuSearchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "key_prop", r.KeyProp)
	pop.SetParam(m, "spu_name", r.SpuName)
	return m
}

type PddGoodsSpuSearchRequestKeyPropItem struct {
	RefPid *int64 `json:"ref_pid,omitempty"`
	Value *string `json:"value,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}
