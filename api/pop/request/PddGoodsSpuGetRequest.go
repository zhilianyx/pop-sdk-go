package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSpuGetRequest struct {
	pop.BaseRequest
	CatId *string `json:"cat_id,omitempty"`
	KeyProp []PddGoodsSpuGetRequestKeyPropItem `json:"key_prop,omitempty"`
}

func (r *PddGoodsSpuGetRequest) GetType() string { return "pdd.goods.spu.get" }

func (r *PddGoodsSpuGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "key_prop", r.KeyProp)
	return m
}

type PddGoodsSpuGetRequestKeyPropItem struct {
	RefPid *int64 `json:"ref_pid,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}
