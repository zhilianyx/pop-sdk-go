package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketGoodsUploadResponse struct {
	pop.PopBaseResponse
	GoodsUploadResponse *PddTicketGoodsUploadResponseGoodsUploadResponse `json:"goods_upload_response,omitempty"`
}

type PddTicketGoodsUploadResponseGoodsUploadResponse struct {
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}
