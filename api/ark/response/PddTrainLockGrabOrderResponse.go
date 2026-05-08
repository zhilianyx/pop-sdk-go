package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainLockGrabOrderResponse struct {
	pop.PopBaseResponse
	Response *PddTrainLockGrabOrderResponseResponse `json:"response,omitempty"`
}

type PddTrainLockGrabOrderResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddTrainLockGrabOrderResponseResponseResult `json:"result,omitempty"`
}

type PddTrainLockGrabOrderResponseResponseResult struct {
	AllowChannel *int `json:"allow_channel,omitempty"`
	CrhAccount *string `json:"crh_account,omitempty"`
	LockReleaseTs *int64 `json:"lock_release_ts,omitempty"`
	OrderAmount *int64 `json:"order_amount,omitempty"`
	PassengerBookInfos []PddTrainLockGrabOrderResponseResponseResultPassengerBookInfosItem `json:"passenger_book_infos,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
}

type PddTrainLockGrabOrderResponseResponseResultPassengerBookInfosItem struct {
	BirthDate *string `json:"birth_date,omitempty"`
	Country *string `json:"country,omitempty"`
	EffectiveDate *string `json:"effective_date,omitempty"`
	Email *string `json:"email,omitempty"`
	IdNoDesensitized *string `json:"id_no_desensitized,omitempty"`
	IdNoSensitized *string `json:"id_no_sensitized,omitempty"`
	IdType *string `json:"id_type,omitempty"`
	MaxTicketAmount *int64 `json:"max_ticket_amount,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PddSubOrderId *string `json:"pdd_sub_order_id,omitempty"`
	Sex *string `json:"sex,omitempty"`
	TicketType *int `json:"ticket_type,omitempty"`
}
