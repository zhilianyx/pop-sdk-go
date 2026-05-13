package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsVideoUploadResponse struct {
	pop.PopBaseResponse
	GoodsVideoUploadResponse *PddGoodsVideoUploadResponseGoodsVideoUploadResponse `json:"goods_video_upload_response,omitempty"`
}

type PddGoodsVideoUploadResponseGoodsVideoUploadResponse struct {
	Id *int64 `json:"id,omitempty"`
	Url *string `json:"url,omitempty"`
	Status *int `json:"status,omitempty"`
}
