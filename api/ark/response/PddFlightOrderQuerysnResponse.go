package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightOrderQuerysnResponse struct {
	pop.PopBaseResponse
	QueryOrderSnResponse *PddFlightOrderQuerysnResponseQueryOrderSnResponse `json:"query_order_sn_response,omitempty"`
}

type PddFlightOrderQuerysnResponseQueryOrderSnResponse struct {
	OrderSn *string `json:"order_sn,omitempty"`
	StatusDesc *string `json:"status_desc,omitempty"`
}
