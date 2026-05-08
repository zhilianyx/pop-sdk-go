package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderAccountAttachmentUploadRequest struct {
	pop.BaseRequest
	AttachmentInfoList []PddOrderAccountAttachmentUploadRequestAttachmentInfoListItem `json:"attachment_info_list,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderAccountAttachmentUploadRequest) GetType() string { return "pdd.order.account.attachment.upload" }

func (r *PddOrderAccountAttachmentUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "attachment_info_list", r.AttachmentInfoList)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}

type PddOrderAccountAttachmentUploadRequestAttachmentInfoListItem struct {
	AttachmentContentList []*string `json:"attachment_content_list,omitempty"`
	AttachmentType *int `json:"attachment_type,omitempty"`
}
