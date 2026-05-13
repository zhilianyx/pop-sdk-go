package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsLatestCommitStatusGetResponse struct {
	pop.PopBaseResponse
	GoodsLatestCommitStatusGetResponse *PddGoodsLatestCommitStatusGetResponseGoodsLatestCommitStatusGetResponse `json:"goods_latest_commit_status_get_response,omitempty"`
}

type PddGoodsLatestCommitStatusGetResponseGoodsLatestCommitStatusGetResponse struct {
	List []PddGoodsLatestCommitStatusGetResponseGoodsLatestCommitStatusGetResponseListItem `json:"list,omitempty"`
}

type PddGoodsLatestCommitStatusGetResponseGoodsLatestCommitStatusGetResponseListItem struct {
	CheckStatus *int `json:"check_status,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	RejectComment *string `json:"reject_comment,omitempty"`
}
