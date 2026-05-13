package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSpecIdGetResponse struct {
	pop.PopBaseResponse
	GoodsSpecIdGetResponse *PddGoodsSpecIdGetResponseGoodsSpecIdGetResponse `json:"goods_spec_id_get_response,omitempty"`
}

type PddGoodsSpecIdGetResponseGoodsSpecIdGetResponse struct {
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
}
