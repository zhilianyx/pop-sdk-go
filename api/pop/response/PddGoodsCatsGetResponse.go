package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCatsGetResponse struct {
	pop.PopBaseResponse
	GoodsCatsGetResponse *PddGoodsCatsGetResponseGoodsCatsGetResponse `json:"goods_cats_get_response,omitempty"`
}

type PddGoodsCatsGetResponseGoodsCatsGetResponse struct {
	GoodsCatsList []PddGoodsCatsGetResponseGoodsCatsGetResponseGoodsCatsListItem `json:"goods_cats_list,omitempty"`
}

type PddGoodsCatsGetResponseGoodsCatsGetResponseGoodsCatsListItem struct {
	CatId *int64 `json:"cat_id,omitempty"`
	CatName *string `json:"cat_name,omitempty"`
	Level *int `json:"level,omitempty"`
	ParentCatId *int64 `json:"parent_cat_id,omitempty"`
}
