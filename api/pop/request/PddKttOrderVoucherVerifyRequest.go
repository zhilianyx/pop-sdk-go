package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderVoucherVerifyRequest struct {
	pop.BaseRequest
	ExternalBizSn *string `json:"external_biz_sn,omitempty"`
	OperationTime *string `json:"operation_time,omitempty"`
	OperationType *int `json:"operation_type,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Reason *string `json:"reason,omitempty"`
	SubOrderSn *string `json:"sub_order_sn,omitempty"`
	VerificationStore *PddKttOrderVoucherVerifyRequestVerificationStore `json:"verification_store,omitempty"`
	VerificationTimes *int `json:"verification_times,omitempty"`
	Verified *bool `json:"verified,omitempty"`
	VoucherId *string `json:"voucher_id,omitempty"`
}

func (r *PddKttOrderVoucherVerifyRequest) GetType() string { return "pdd.ktt.order.voucher.verify" }

func (r *PddKttOrderVoucherVerifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "external_biz_sn", r.ExternalBizSn)
	pop.SetParam(m, "operation_time", r.OperationTime)
	pop.SetParam(m, "operation_type", r.OperationType)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "reason", r.Reason)
	pop.SetParam(m, "sub_order_sn", r.SubOrderSn)
	pop.SetParam(m, "verification_store", r.VerificationStore)
	pop.SetParam(m, "verification_times", r.VerificationTimes)
	pop.SetParam(m, "verified", r.Verified)
	pop.SetParam(m, "voucher_id", r.VoucherId)
	return m
}

type PddKttOrderVoucherVerifyRequestVerificationStore struct {
	ExternalStoreNo *string `json:"external_store_no,omitempty"`
	StoreAddressDetail *string `json:"store_address_detail,omitempty"`
	StoreCity *string `json:"store_city,omitempty"`
	StoreDistrict *string `json:"store_district,omitempty"`
	StoreName *string `json:"store_name,omitempty"`
	StorePhone *string `json:"store_phone,omitempty"`
	StoreProvince *string `json:"store_province,omitempty"`
}
