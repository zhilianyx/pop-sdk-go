package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOverseaClearanceGetResponse struct {
	pop.PopBaseResponse
	ClearanceResponse *PddOverseaClearanceGetResponseClearanceResponse `json:"clearance_response,omitempty"`
}

type PddOverseaClearanceGetResponseClearanceResponse struct {
	IdCardName *string `json:"id_card_name,omitempty"`
	IdCardNo *string `json:"id_card_no,omitempty"`
	InnerTransactionId *string `json:"inner_transaction_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PayNo *string `json:"pay_no,omitempty"`
	PayType *string `json:"pay_type,omitempty"`
	IdCardBackUrl *string `json:"id_card_back_url,omitempty"`
	IdCardFrontUrl *string `json:"id_card_front_url,omitempty"`
}
