package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsTicketImageUploadResponse struct {
	pop.PopBaseResponse
	LogisticsTicketImageUploadResponse *PddLogisticsTicketImageUploadResponseLogisticsTicketImageUploadResponse `json:"logistics_ticket_image_upload_response,omitempty"`
}

type PddLogisticsTicketImageUploadResponseLogisticsTicketImageUploadResponse struct {
	ImageUrl *string `json:"image_url,omitempty"`
}
