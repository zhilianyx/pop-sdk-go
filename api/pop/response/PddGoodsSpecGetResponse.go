package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSpecGetResponse struct {
	pop.PopBaseResponse
	GoodsSpecGetResponse *PddGoodsSpecGetResponseGoodsSpecGetResponse `json:"goods_spec_get_response,omitempty"`
}

type PddGoodsSpecGetResponseGoodsSpecGetResponse struct {
	GoodsSpecList []PddGoodsSpecGetResponseGoodsSpecGetResponseGoodsSpecListItem `json:"goods_spec_list,omitempty"`
}

type PddGoodsSpecGetResponseGoodsSpecGetResponseGoodsSpecListItem struct {
	CatId *int64 `json:"cat_id,omitempty"`
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	ParentSpecName *string `json:"parent_spec_name,omitempty"`
}
