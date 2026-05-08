package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSubmitGoodsCommitResponse struct {
	pop.PopBaseResponse
	GoodsUpdateResponse *PddGoodsSubmitGoodsCommitResponseGoodsUpdateResponse `json:"goods_update_response,omitempty"`
}

type PddGoodsSubmitGoodsCommitResponseGoodsUpdateResponse struct {
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MatchedSpuId *int64 `json:"matched_spu_id,omitempty"`
}
