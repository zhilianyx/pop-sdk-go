package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCommitStatusGetResponse struct {
	pop.PopBaseResponse
	GoodsCommitStatusGetResponse *PddGoodsCommitStatusGetResponseGoodsCommitStatusGetResponse `json:"goods_commit_status_get_response,omitempty"`
}

type PddGoodsCommitStatusGetResponseGoodsCommitStatusGetResponse struct {
	List []PddGoodsCommitStatusGetResponseGoodsCommitStatusGetResponseListItem `json:"list,omitempty"`
}

type PddGoodsCommitStatusGetResponseGoodsCommitStatusGetResponseListItem struct {
	CheckStatus *int `json:"check_status,omitempty"`
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	RejectComment *string `json:"reject_comment,omitempty"`
}
