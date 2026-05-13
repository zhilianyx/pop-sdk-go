package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsEditGoodsCommitResponse struct {
	pop.PopBaseResponse
	GoodsUpdateResponse *PddGoodsEditGoodsCommitResponseGoodsUpdateResponse `json:"goods_update_response,omitempty"`
}

type PddGoodsEditGoodsCommitResponseGoodsUpdateResponse struct {
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MatchedSpuId *int64 `json:"matched_spu_id,omitempty"`
}
