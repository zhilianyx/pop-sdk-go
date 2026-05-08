package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudWmsOrderSendResponse struct {
	pop.PopBaseResponse
	SendResponse *PddCloudWmsOrderSendResponseSendResponse `json:"send_response,omitempty"`
}

type PddCloudWmsOrderSendResponseSendResponse struct {
	Data *PddCloudWmsOrderSendResponseSendResponseData `json:"data,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
}

type PddCloudWmsOrderSendResponseSendResponseData struct {
	DeliveryOrderId *string `json:"delivery_order_id,omitempty"`
	LogisticsCode *string `json:"logistics_code,omitempty"`
	WarehouseCode *string `json:"warehouse_code,omitempty"`
	WarehouseType *string `json:"warehouse_type,omitempty"`
	CreateTime *string `json:"create_time,omitempty"`
}
