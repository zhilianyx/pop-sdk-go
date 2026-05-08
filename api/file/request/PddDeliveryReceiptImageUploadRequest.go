package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDeliveryReceiptImageUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddDeliveryReceiptImageUploadRequest) GetType() string { return "pdd.delivery.receipt.image.upload" }

func (r *PddDeliveryReceiptImageUploadRequest) GetPlatform() int { return 2 }

func (r *PddDeliveryReceiptImageUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddDeliveryReceiptImageUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
