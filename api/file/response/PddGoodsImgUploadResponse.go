package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsImgUploadResponse struct {
	pop.PopBaseResponse
	GoodsImgUploadResponse *PddGoodsImgUploadResponseGoodsImgUploadResponse `json:"goods_img_upload_response,omitempty"`
}

type PddGoodsImgUploadResponseGoodsImgUploadResponse struct {
	Url *string `json:"url,omitempty"`
}
