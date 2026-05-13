package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsOuterCatMappingGetResponse struct {
	pop.PopBaseResponse
	OuterCatMappingGetResponse *PddGoodsOuterCatMappingGetResponseOuterCatMappingGetResponse `json:"outer_cat_mapping_get_response,omitempty"`
}

type PddGoodsOuterCatMappingGetResponseOuterCatMappingGetResponse struct {
	CatId1 *int64 `json:"cat_id1,omitempty"`
	CatId2 *int64 `json:"cat_id2,omitempty"`
	CatId3 *int64 `json:"cat_id3,omitempty"`
	CatId4 *int64 `json:"cat_id4,omitempty"`
}
