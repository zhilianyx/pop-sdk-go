package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsFileInfoGetResponse struct {
	pop.PopBaseResponse
	GoodsFileInfoResponse *PddGoodsFileInfoGetResponseGoodsFileInfoResponse `json:"goods_file_info_response,omitempty"`
}

type PddGoodsFileInfoGetResponseGoodsFileInfoResponse struct {
	List []PddGoodsFileInfoGetResponseGoodsFileInfoResponseListItem `json:"list,omitempty"`
}

type PddGoodsFileInfoGetResponseGoodsFileInfoResponseListItem struct {
	FileId *int64 `json:"file_id,omitempty"`
	Status *int `json:"status,omitempty"`
	Url *string `json:"url,omitempty"`
}
