package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTicketSkuRuleGetResponse struct {
	pop.PopBaseResponse
	Response *PddTicketSkuRuleGetResponseResponse `json:"response,omitempty"`
}

type PddTicketSkuRuleGetResponseResponse struct {
	BookerInfoLimitation *PddTicketSkuRuleGetResponseResponseBookerInfoLimitation `json:"booker_info_limitation,omitempty"`
	BookingNotice *PddTicketSkuRuleGetResponseResponseBookingNotice `json:"booking_notice,omitempty"`
	OrderLimitation *PddTicketSkuRuleGetResponseResponseOrderLimitation `json:"order_limitation,omitempty"`
	OutRuleId *string `json:"out_rule_id,omitempty"`
	ProviderContactInfo *PddTicketSkuRuleGetResponseResponseProviderContactInfo `json:"provider_contact_info,omitempty"`
	RefundLimitations *PddTicketSkuRuleGetResponseResponseRefundLimitations `json:"refund_limitations,omitempty"`
	RuleId *string `json:"rule_id,omitempty"`
	RuleName *string `json:"rule_name,omitempty"`
	RuleVersion *string `json:"rule_version,omitempty"`
	TravelerInfoLimitation *PddTicketSkuRuleGetResponseResponseTravelerInfoLimitation `json:"traveler_info_limitation,omitempty"`
	ValidLimitation *PddTicketSkuRuleGetResponseResponseValidLimitation `json:"valid_limitation,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseBookerInfoLimitation struct {
	BookerRequired *int `json:"booker_required,omitempty"`
	Mobile *int `json:"mobile,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseBookingNotice struct {
	EnterAddress *string `json:"enter_address,omitempty"`
	EnterTime []PddTicketSkuRuleGetResponseResponseBookingNoticeEnterTimeItem `json:"enter_time,omitempty"`
	EnterWays *string `json:"enter_ways,omitempty"`
	ExtraDesc *string `json:"extra_desc,omitempty"`
	FeeInclude *string `json:"fee_include,omitempty"`
	FeeNotInclude *string `json:"fee_not_include,omitempty"`
	ImportantNotice *string `json:"important_notice,omitempty"`
	PassTimeLimit *int `json:"pass_time_limit,omitempty"`
	TicketPlace *string `json:"ticket_place,omitempty"`
	TicketTime []PddTicketSkuRuleGetResponseResponseBookingNoticeTicketTimeItem `json:"ticket_time,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseBookingNoticeEnterTimeItem struct {
	Comment *string `json:"comment,omitempty"`
	EndAt *string `json:"end_at,omitempty"`
	StartAt *string `json:"start_at,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseBookingNoticeTicketTimeItem struct {
	Comment *string `json:"comment,omitempty"`
	EndAt *string `json:"end_at,omitempty"`
	StartAt *string `json:"start_at,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseOrderLimitation struct {
	CycleLength *int `json:"cycle_length,omitempty"`
	LimitationType *int `json:"limitation_type,omitempty"`
	LimitCycle *int `json:"limit_cycle,omitempty"`
	LimitNum *int `json:"limit_num,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseProviderContactInfo struct {
	ProviderBusinessHour []PddTicketSkuRuleGetResponseResponseProviderContactInfoProviderBusinessHourItem `json:"provider_business_hour,omitempty"`
	ProviderName *string `json:"provider_name,omitempty"`
	ProviderTelephone *string `json:"provider_telephone,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseProviderContactInfoProviderBusinessHourItem struct {
	CloseAt *string `json:"close_at,omitempty"`
	OpenAt *string `json:"open_at,omitempty"`
	TimeInfo *string `json:"time_info,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseRefundLimitations struct {
	IsRefundable *int `json:"is_refundable,omitempty"`
	RefundRules []PddTicketSkuRuleGetResponseResponseRefundLimitationsRefundRulesItem `json:"refund_rules,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseRefundLimitationsRefundRulesItem struct {
	AheadTime *int `json:"ahead_time,omitempty"`
	DeductionFee *int `json:"deduction_fee,omitempty"`
	DeductionUnit *int `json:"deduction_unit,omitempty"`
	Type *int `json:"type,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseTravelerInfoLimitation struct {
	Credential *int `json:"credential,omitempty"`
	Name *int `json:"name,omitempty"`
	TravelerRequired *int `json:"traveler_required,omitempty"`
}

type PddTicketSkuRuleGetResponseResponseValidLimitation struct {
	DaysTime *int `json:"days_time,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
	TimeType *int `json:"time_type,omitempty"`
}
