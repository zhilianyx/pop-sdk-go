package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsIsvTraceNotifySubResponse struct {
	pop.PopBaseResponse
	LogisticsIsvTraceNotifySub *PddLogisticsIsvTraceNotifySubResponseLogisticsIsvTraceNotifySub `json:"logistics_isv_trace_notify_sub,omitempty"`
}

type PddLogisticsIsvTraceNotifySubResponseLogisticsIsvTraceNotifySub struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
