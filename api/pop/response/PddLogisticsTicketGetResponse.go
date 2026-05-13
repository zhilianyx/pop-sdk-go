package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsTicketGetResponse struct {
	pop.PopBaseResponse
	LogisticsTicketGetResponse *PddLogisticsTicketGetResponseLogisticsTicketGetResponse `json:"logistics_ticket_get_response,omitempty"`
}

type PddLogisticsTicketGetResponseLogisticsTicketGetResponse struct {
	LogisticsTicketList []PddLogisticsTicketGetResponseLogisticsTicketGetResponseLogisticsTicketListItem `json:"logistics_ticket_list,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddLogisticsTicketGetResponseLogisticsTicketGetResponseLogisticsTicketListItem struct {
	AreaName *string `json:"area_name,omitempty"`
	AttachUrl []*string `json:"attach_url,omitempty"`
	AttachmentUrlsByCustomer []*string `json:"attachment_urls_by_customer,omitempty"`
	CabinetCode *string `json:"cabinet_code,omitempty"`
	CompensateAmount *int64 `json:"compensate_amount,omitempty"`
	CompensateState *int `json:"compensate_state,omitempty"`
	CreateType *int `json:"create_type,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
	Description *string `json:"description,omitempty"`
	Duty *int `json:"duty,omitempty"`
	ExpressAttachment []PddLogisticsTicketGetResponseLogisticsTicketGetResponseLogisticsTicketListItemExpressAttachmentItem `json:"express_attachment,omitempty"`
	ExpressCompanyId *int64 `json:"express_company_id,omitempty"`
	ExpressDealer *string `json:"express_dealer,omitempty"`
	ExpressDealerContact *string `json:"express_dealer_contact,omitempty"`
	HandleResult *string `json:"handle_result,omitempty"`
	MailOrderSn *string `json:"mail_order_sn,omitempty"`
	PayAmount *int64 `json:"pay_amount,omitempty"`
	PreDeliveryId *string `json:"pre_delivery_id,omitempty"`
	ReceiveAddress *string `json:"receive_address,omitempty"`
	ReceiveContact *string `json:"receive_contact,omitempty"`
	ReceiveName *string `json:"receive_name,omitempty"`
	RetreatCount *int64 `json:"retreat_count,omitempty"`
	SendAddress *string `json:"send_address,omitempty"`
	SignState *int `json:"sign_state,omitempty"`
	Source *int `json:"source,omitempty"`
	Status *int `json:"status,omitempty"`
	SubTypeIds []*int `json:"sub_type_ids,omitempty"`
	TicketId *int64 `json:"ticket_id,omitempty"`
	Title *string `json:"title,omitempty"`
	TypeId *int64 `json:"type_id,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
	UrgentType *int `json:"urgent_type,omitempty"`
	WaybillNo *string `json:"waybill_no,omitempty"`
}

type PddLogisticsTicketGetResponseLogisticsTicketGetResponseLogisticsTicketListItemExpressAttachmentItem struct {
	Url *string `json:"url,omitempty"`
}
