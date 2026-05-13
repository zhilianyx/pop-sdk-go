package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketSkuRuleAddRequest struct {
	pop.BaseRequest
	BookerInfoLimitation *PddTicketSkuRuleAddRequestBookerInfoLimitation `json:"booker_info_limitation,omitempty"`
	BookingNotice *PddTicketSkuRuleAddRequestBookingNotice `json:"booking_notice,omitempty"`
	OrderLimitation *PddTicketSkuRuleAddRequestOrderLimitation `json:"order_limitation,omitempty"`
	OutRuleId *string `json:"out_rule_id,omitempty"`
	ProviderContactInfo *PddTicketSkuRuleAddRequestProviderContactInfo `json:"provider_contact_info,omitempty"`
	RefundLimitations *PddTicketSkuRuleAddRequestRefundLimitations `json:"refund_limitations,omitempty"`
	RuleName *string `json:"rule_name,omitempty"`
	TravelerInfoLimitation *PddTicketSkuRuleAddRequestTravelerInfoLimitation `json:"traveler_info_limitation,omitempty"`
	ValidLimitation *PddTicketSkuRuleAddRequestValidLimitation `json:"valid_limitation,omitempty"`
}

func (r *PddTicketSkuRuleAddRequest) GetType() string { return "pdd.ticket.sku.rule.add" }

func (r *PddTicketSkuRuleAddRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "booker_info_limitation", r.BookerInfoLimitation)
	pop.SetParam(m, "booking_notice", r.BookingNotice)
	pop.SetParam(m, "order_limitation", r.OrderLimitation)
	pop.SetParam(m, "out_rule_id", r.OutRuleId)
	pop.SetParam(m, "provider_contact_info", r.ProviderContactInfo)
	pop.SetParam(m, "refund_limitations", r.RefundLimitations)
	pop.SetParam(m, "rule_name", r.RuleName)
	pop.SetParam(m, "traveler_info_limitation", r.TravelerInfoLimitation)
	pop.SetParam(m, "valid_limitation", r.ValidLimitation)
	return m
}

type PddTicketSkuRuleAddRequestBookerInfoLimitation struct {
	BookerRequired *int `json:"booker_required,omitempty"`
	Mobile *int `json:"mobile,omitempty"`
}

type PddTicketSkuRuleAddRequestBookingNotice struct {
	EnterAddress *string `json:"enter_address,omitempty"`
	EnterTime []PddTicketSkuRuleAddRequestBookingNoticeEnterTimeItem `json:"enter_time,omitempty"`
	EnterWays *string `json:"enter_ways,omitempty"`
	ExtraDesc *string `json:"extra_desc,omitempty"`
	FeeInclude *string `json:"fee_include,omitempty"`
	FeeNotInclude *string `json:"fee_not_include,omitempty"`
	ImportantNotice *string `json:"important_notice,omitempty"`
	PassTimeLimit *int `json:"pass_time_limit,omitempty"`
	TicketPlace *string `json:"ticket_place,omitempty"`
	TicketTime []PddTicketSkuRuleAddRequestBookingNoticeTicketTimeItem `json:"ticket_time,omitempty"`
}

type PddTicketSkuRuleAddRequestBookingNoticeEnterTimeItem struct {
	Comment *string `json:"comment,omitempty"`
	EndAt *string `json:"end_at,omitempty"`
	StartAt *string `json:"start_at,omitempty"`
}

type PddTicketSkuRuleAddRequestBookingNoticeTicketTimeItem struct {
	Comment *string `json:"comment,omitempty"`
	EndAt *string `json:"end_at,omitempty"`
	StartAt *string `json:"start_at,omitempty"`
}

type PddTicketSkuRuleAddRequestOrderLimitation struct {
	CycleLength *int `json:"cycle_length,omitempty"`
	LimitationType *int `json:"limitation_type,omitempty"`
	LimitCycle *int `json:"limit_cycle,omitempty"`
	LimitNum *int `json:"limit_num,omitempty"`
}

type PddTicketSkuRuleAddRequestProviderContactInfo struct {
	ProviderBusinessHour []PddTicketSkuRuleAddRequestProviderContactInfoProviderBusinessHourItem `json:"provider_business_hour,omitempty"`
	ProviderName *string `json:"provider_name,omitempty"`
	ProviderTelephone *string `json:"provider_telephone,omitempty"`
}

type PddTicketSkuRuleAddRequestProviderContactInfoProviderBusinessHourItem struct {
	CloseAt *string `json:"close_at,omitempty"`
	OpenAt *string `json:"open_at,omitempty"`
	TimeInfo *string `json:"time_info,omitempty"`
}

type PddTicketSkuRuleAddRequestRefundLimitations struct {
	IsRefundable *int `json:"is_refundable,omitempty"`
	RefundRules []PddTicketSkuRuleAddRequestRefundLimitationsRefundRulesItem `json:"refund_rules,omitempty"`
}

type PddTicketSkuRuleAddRequestRefundLimitationsRefundRulesItem struct {
	AheadTime *int `json:"ahead_time,omitempty"`
	DeductionFee *int `json:"deduction_fee,omitempty"`
	DeductionUnit *int `json:"deduction_unit,omitempty"`
	Type *int `json:"type,omitempty"`
}

type PddTicketSkuRuleAddRequestTravelerInfoLimitation struct {
	Credential *int `json:"credential,omitempty"`
	Name *int `json:"name,omitempty"`
	TravelerRequired *int `json:"traveler_required,omitempty"`
}

type PddTicketSkuRuleAddRequestValidLimitation struct {
	DaysTime *int `json:"days_time,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
	TimeType *int `json:"time_type,omitempty"`
}
