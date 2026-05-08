package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRefundStatusCheckResponse struct {
	pop.PopBaseResponse
	RefundStatusCheckResponse *PddRefundStatusCheckResponseRefundStatusCheckResponse `json:"refund_status_check_response,omitempty"`
}

type PddRefundStatusCheckResponseRefundStatusCheckResponse struct {
	OrderSnsExistsRefund []PddRefundStatusCheckResponseRefundStatusCheckResponseOrderSnsExistsRefundItem `json:"order_sns_exists_refund,omitempty"`
}

type PddRefundStatusCheckResponseRefundStatusCheckResponseOrderSnsExistsRefundItem struct {
	OrderSn *string `json:"order_sn,omitempty"`
}
