package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVirtualMobileChargeNotifyRequest struct {
	pop.BaseRequest
	ChargeCerti []PddVirtualMobileChargeNotifyRequestChargeCertiItem `json:"charge_certi,omitempty"`
	EleInvoice *int `json:"ele_invoice,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OuterOrderSn *string `json:"outer_order_sn,omitempty"`
	Status *string `json:"status,omitempty"`
}

func (r *PddVirtualMobileChargeNotifyRequest) GetType() string { return "pdd.virtual.mobile.charge.notify" }

func (r *PddVirtualMobileChargeNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "charge_certi", r.ChargeCerti)
	pop.SetParam(m, "ele_invoice", r.EleInvoice)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "outer_order_sn", r.OuterOrderSn)
	pop.SetParam(m, "status", r.Status)
	return m
}

type PddVirtualMobileChargeNotifyRequestChargeCertiItem struct {
	ChargeCertiAmount *int64 `json:"charge_certi_amount,omitempty"`
	ChargeCertiDate *string `json:"charge_certi_date,omitempty"`
	ChargeCertiMobile *string `json:"charge_certi_mobile,omitempty"`
	ChargeCertiMobileTail *string `json:"charge_certi_mobile_tail,omitempty"`
	ChargeCertiOrderSn *string `json:"charge_certi_order_sn,omitempty"`
	ChargeCertiText *string `json:"charge_certi_text,omitempty"`
	MerchantOuterId *string `json:"merchant_outer_id,omitempty"`
}
