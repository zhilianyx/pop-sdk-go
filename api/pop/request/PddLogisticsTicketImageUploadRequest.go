package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsTicketImageUploadRequest struct {
	pop.BaseRequest
	Image *string `json:"image,omitempty"`
}

func (r *PddLogisticsTicketImageUploadRequest) GetType() string { return "pdd.logistics.ticket.image.upload" }

func (r *PddLogisticsTicketImageUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "image", r.Image)
	return m
}
