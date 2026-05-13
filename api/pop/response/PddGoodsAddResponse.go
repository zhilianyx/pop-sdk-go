package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsAddResponse struct {
	pop.PopBaseResponse
	GoodsAddResponse *PddGoodsAddResponseGoodsAddResponse `json:"goods_add_response,omitempty"`
}

type PddGoodsAddResponseGoodsAddResponse struct {
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MatchedSpuId *int64 `json:"matched_spu_id,omitempty"`
}
