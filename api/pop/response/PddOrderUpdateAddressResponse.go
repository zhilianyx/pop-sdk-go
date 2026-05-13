package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderUpdateAddressResponse struct {
	pop.PopBaseResponse
	Response *PddOrderUpdateAddressResponseResponse `json:"response,omitempty"`
}

type PddOrderUpdateAddressResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddOrderUpdateAddressResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddOrderUpdateAddressResponseResponseResult struct {
	Msg *string `json:"msg,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
