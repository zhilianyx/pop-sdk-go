package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsAuthorizationCatsResponse struct {
	pop.PopBaseResponse
	GoodsAuthCatsGetResponse *PddGoodsAuthorizationCatsResponseGoodsAuthCatsGetResponse `json:"goods_auth_cats_get_response,omitempty"`
}

type PddGoodsAuthorizationCatsResponseGoodsAuthCatsGetResponse struct {
	GoodsCatsList []PddGoodsAuthorizationCatsResponseGoodsAuthCatsGetResponseGoodsCatsListItem `json:"goods_cats_list,omitempty"`
}

type PddGoodsAuthorizationCatsResponseGoodsAuthCatsGetResponseGoodsCatsListItem struct {
	CatId *int64 `json:"cat_id,omitempty"`
	CatName *string `json:"cat_name,omitempty"`
	Leaf *bool `json:"leaf,omitempty"`
}
