package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainQueryHbOrderResponse struct {
	pop.PopBaseResponse
	Response *PddTrainQueryHbOrderResponseResponse `json:"response,omitempty"`
}

type PddTrainQueryHbOrderResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddTrainQueryHbOrderResponseResponseResult `json:"result,omitempty"`
}

type PddTrainQueryHbOrderResponseResponseResult struct {
	HbOrderId *string `json:"hb_order_id,omitempty"`
	RealizeName *string `json:"realize_name,omitempty"`
	RealizeStatus *string `json:"realize_status,omitempty"`
}
