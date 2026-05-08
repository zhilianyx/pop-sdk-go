package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderSearchOrderResponse struct {
	pop.PopBaseResponse
	SearchOrderResponse *PddOrderSearchOrderResponseSearchOrderResponse `json:"search_order_response,omitempty"`
}

type PddOrderSearchOrderResponseSearchOrderResponse struct {
	OrderSnList []*string `json:"order_sn_list,omitempty"`
}
