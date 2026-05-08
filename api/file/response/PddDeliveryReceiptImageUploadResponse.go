package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDeliveryReceiptImageUploadResponse struct {
	pop.PopBaseResponse
	DeliveryReceiptImgUploadResponse *PddDeliveryReceiptImageUploadResponseDeliveryReceiptImgUploadResponse `json:"delivery_receipt_img_upload_response,omitempty"`
}

type PddDeliveryReceiptImageUploadResponseDeliveryReceiptImgUploadResponse struct {
	Url *string `json:"url,omitempty"`
}
