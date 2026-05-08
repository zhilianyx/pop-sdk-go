package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsFilespaceImageUploadResponse struct {
	pop.PopBaseResponse
	GoodsFilespaceImageUploadResponse *PddGoodsFilespaceImageUploadResponseGoodsFilespaceImageUploadResponse `json:"goods_filespace_image_upload_response,omitempty"`
}

type PddGoodsFilespaceImageUploadResponseGoodsFilespaceImageUploadResponse struct {
	FileId *int64 `json:"file_id,omitempty"`
	Url *string `json:"url,omitempty"`
}
