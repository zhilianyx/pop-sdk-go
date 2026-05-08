package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderAccountAttachmentUploadResponse struct {
	pop.PopBaseResponse
	Result *PddOrderAccountAttachmentUploadResponseResult `json:"result,omitempty"`
}

type PddOrderAccountAttachmentUploadResponseResult struct {
	UploadTime *int64 `json:"upload_time,omitempty"`
}
