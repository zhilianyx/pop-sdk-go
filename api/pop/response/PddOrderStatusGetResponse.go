package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderStatusGetResponse struct {
	pop.PopBaseResponse
	OrderStatusGetResponse *PddOrderStatusGetResponseOrderStatusGetResponse `json:"order_status_get_response,omitempty"`
}

type PddOrderStatusGetResponseOrderStatusGetResponse struct {
	OrderStatusList []PddOrderStatusGetResponseOrderStatusGetResponseOrderStatusListItem `json:"order_status_list,omitempty"`
}

type PddOrderStatusGetResponseOrderStatusGetResponseOrderStatusListItem struct {
	OrderSn *string `json:"orderSn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
}
