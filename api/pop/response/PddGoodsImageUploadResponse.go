package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsImageUploadResponse struct {
	pop.PopBaseResponse
	GoodsImageUploadResponse *PddGoodsImageUploadResponseGoodsImageUploadResponse `json:"goods_image_upload_response,omitempty"`
}

type PddGoodsImageUploadResponseGoodsImageUploadResponse struct {
	ImageUrl *string `json:"image_url,omitempty"`
}
