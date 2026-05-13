package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsGetRelationResponse struct {
	pop.PopBaseResponse
	QueryGoodsRelationResponse []PddGoodsGetRelationResponseQueryGoodsRelationResponseItem `json:"query_goods_relation_response,omitempty"`
}

type PddGoodsGetRelationResponseQueryGoodsRelationResponseItem struct {
	OutGoodsId *string `json:"out_goods_id,omitempty"`
	PddGoodsId *int64 `json:"pdd_goods_id,omitempty"`
}
