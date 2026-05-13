package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsChildSkuEditResponse struct {
	pop.PopBaseResponse
	ChildSkuEditResponse *PddGoodsChildSkuEditResponseChildSkuEditResponse `json:"child_sku_edit_response,omitempty"`
}

type PddGoodsChildSkuEditResponseChildSkuEditResponse struct {
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}
