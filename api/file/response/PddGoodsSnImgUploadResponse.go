package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSnImgUploadResponse struct {
	pop.PopBaseResponse
	GoodsImgSnUploadResponse *PddGoodsSnImgUploadResponseGoodsImgSnUploadResponse `json:"goods_img_sn_upload_response,omitempty"`
}

type PddGoodsSnImgUploadResponseGoodsImgSnUploadResponse struct {
	Url *string `json:"url,omitempty"`
}
