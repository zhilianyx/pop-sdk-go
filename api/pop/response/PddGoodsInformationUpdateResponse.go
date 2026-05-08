package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsInformationUpdateResponse struct {
	pop.PopBaseResponse
	GoodsUpdateResponse *PddGoodsInformationUpdateResponseGoodsUpdateResponse `json:"goods_update_response,omitempty"`
}

type PddGoodsInformationUpdateResponseGoodsUpdateResponse struct {
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
	MatchedSpuId *int64 `json:"matched_spu_id,omitempty"`
}
