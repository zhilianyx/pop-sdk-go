package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFlightOrderQuerysnRequest struct {
	pop.BaseRequest
	TraceId *string `json:"trace_id,omitempty"`
	TravelSn *string `json:"travel_sn,omitempty"`
}

func (r *PddFlightOrderQuerysnRequest) GetType() string { return "pdd.flight.order.querysn" }

func (r *PddFlightOrderQuerysnRequest) GetPlatform() int { return 1 }

func (r *PddFlightOrderQuerysnRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "trace_id", r.TraceId)
	pop.SetParam(m, "travel_sn", r.TravelSn)
	return m
}
