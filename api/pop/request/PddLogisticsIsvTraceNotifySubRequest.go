package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsIsvTraceNotifySubRequest struct {
	pop.BaseRequest
	ShipCode *string `json:"ship_code,omitempty"`
	Tel *string `json:"tel,omitempty"`
	TrackNo *string `json:"track_no,omitempty"`
}

func (r *PddLogisticsIsvTraceNotifySubRequest) GetType() string { return "pdd.logistics.isv.trace.notify.sub" }

func (r *PddLogisticsIsvTraceNotifySubRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ship_code", r.ShipCode)
	pop.SetParam(m, "tel", r.Tel)
	pop.SetParam(m, "track_no", r.TrackNo)
	return m
}
