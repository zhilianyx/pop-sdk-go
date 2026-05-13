package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCommitListGetResponse struct {
	pop.PopBaseResponse
	GoodsCommitListGetResponse *PddGoodsCommitListGetResponseGoodsCommitListGetResponse `json:"goods_commit_list_get_response,omitempty"`
}

type PddGoodsCommitListGetResponseGoodsCommitListGetResponse struct {
	List []PddGoodsCommitListGetResponseGoodsCommitListGetResponseListItem `json:"list,omitempty"`
	Total *int64 `json:"total,omitempty"`
}

type PddGoodsCommitListGetResponseGoodsCommitListGetResponseListItem struct {
	CheckStatus *int `json:"check_status,omitempty"`
	CheckedTime *int `json:"checked_time,omitempty"`
	CommitId *int64 `json:"commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	IsShop *int `json:"is_shop,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	RejectComment *string `json:"reject_comment,omitempty"`
	SubmitTime *int `json:"submit_time,omitempty"`
}
