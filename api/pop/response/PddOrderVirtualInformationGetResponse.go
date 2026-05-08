package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderVirtualInformationGetResponse struct {
	pop.PopBaseResponse
	OrderVirtualInformationResponse *PddOrderVirtualInformationGetResponseOrderVirtualInformationResponse `json:"order_virtual_information_response,omitempty"`
}

type PddOrderVirtualInformationGetResponseOrderVirtualInformationResponse struct {
	ContactMobile *string `json:"contact_mobile,omitempty"`
	ContactPhone *string `json:"contact_phone,omitempty"`
	IdCardName *string `json:"id_card_name,omitempty"`
	IdCardNum *string `json:"id_card_num,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PhoneNumberChosenByUser *string `json:"phone_number_chosen_by_user,omitempty"`
}
