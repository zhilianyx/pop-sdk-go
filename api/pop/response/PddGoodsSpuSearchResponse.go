package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSpuSearchResponse struct {
	pop.PopBaseResponse
	SpuSearchResponse *PddGoodsSpuSearchResponseSpuSearchResponse `json:"spu_search_response,omitempty"`
}

type PddGoodsSpuSearchResponseSpuSearchResponse struct {
	SpuList []PddGoodsSpuSearchResponseSpuSearchResponseSpuListItem `json:"spu_list,omitempty"`
}

type PddGoodsSpuSearchResponseSpuSearchResponseSpuListItem struct {
	CatId *int64 `json:"cat_id,omitempty"`
	KeyProp []PddGoodsSpuSearchResponseSpuSearchResponseSpuListItemKeyPropItem `json:"key_prop,omitempty"`
	SpuName *string `json:"spu_name,omitempty"`
}

type PddGoodsSpuSearchResponseSpuSearchResponseSpuListItemKeyPropItem struct {
	RefPid *int64 `json:"ref_pid,omitempty"`
	Value *string `json:"value,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}
