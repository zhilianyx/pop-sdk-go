package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFlightCallbackNotifyChangeapplyreplyRequest struct {
	pop.BaseRequest
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	OutChangeNo *string `json:"out_change_no,omitempty"`
	OutOrderNo *string `json:"out_order_no,omitempty"`
	ParentTravelSn *string `json:"parent_travel_sn,omitempty"`
	PassengerInfoList []PddFlightCallbackNotifyChangeapplyreplyRequestPassengerInfoListItem `json:"passenger_info_list,omitempty"`
	ReviewChangeType *int `json:"review_change_type,omitempty"`
	SubTraceId *string `json:"sub_trace_id,omitempty"`
	TraceId *string `json:"trace_id,omitempty"`
}

func (r *PddFlightCallbackNotifyChangeapplyreplyRequest) GetType() string { return "pdd.flight.callback.notify.changeapplyreply" }

func (r *PddFlightCallbackNotifyChangeapplyreplyRequest) GetPlatform() int { return 1 }

func (r *PddFlightCallbackNotifyChangeapplyreplyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "error_code", r.ErrorCode)
	pop.SetParam(m, "error_msg", r.ErrorMsg)
	pop.SetParam(m, "out_change_no", r.OutChangeNo)
	pop.SetParam(m, "out_order_no", r.OutOrderNo)
	pop.SetParam(m, "parent_travel_sn", r.ParentTravelSn)
	pop.SetParam(m, "passenger_info_list", r.PassengerInfoList)
	pop.SetParam(m, "review_change_type", r.ReviewChangeType)
	pop.SetParam(m, "sub_trace_id", r.SubTraceId)
	pop.SetParam(m, "trace_id", r.TraceId)
	return m
}

type PddFlightCallbackNotifyChangeapplyreplyRequestPassengerInfoListItem struct {
	AirportTax *int64 `json:"airport_tax,omitempty"`
	AirportTaxDiff *int64 `json:"airport_tax_diff,omitempty"`
	BasePrice *int64 `json:"base_price,omitempty"`
	BasePriceDiff *int64 `json:"base_price_diff,omitempty"`
	FuelTax *string `json:"fuel_tax,omitempty"`
	FuelTaxDiff *int64 `json:"fuel_tax_diff,omitempty"`
	OriginTicketNo *string `json:"origin_ticket_no,omitempty"`
	Pay *int64 `json:"pay,omitempty"`
	PayFee *int64 `json:"pay_fee,omitempty"`
	SubOutChangeNo *string `json:"sub_out_change_no,omitempty"`
	TravelSn *string `json:"travel_sn,omitempty"`
}
