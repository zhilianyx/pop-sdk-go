package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCpsUnitCreateResponse struct {
	pop.PopBaseResponse
	FailedVos []PddGoodsCpsUnitCreateResponseFailedVosItem `json:"failed_vos,omitempty"`
}

type PddGoodsCpsUnitCreateResponseFailedVosItem struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	Reason *string `json:"reason,omitempty"`
}
