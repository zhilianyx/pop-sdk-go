package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherPhysicalGoodsSendRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	OutBizNo *string `json:"out_biz_no,omitempty"`
	VoucherList []PddVoucherPhysicalGoodsSendRequestVoucherListItem `json:"voucher_list,omitempty"`
	LogisticsType *int `json:"logistics_type,omitempty"`
	Recipient *string `json:"recipient,omitempty"`
	RecipientMobile *string `json:"recipient_mobile,omitempty"`
	RecipientAddress *string `json:"recipient_address,omitempty"`
	LogisticsNo *string `json:"logistics_no,omitempty"`
	LogisticsCompanyId *string `json:"logistics_company_id,omitempty"`
	LogisticsCompany *string `json:"logistics_company,omitempty"`
}

func (r *PddVoucherPhysicalGoodsSendRequest) GetType() string { return "pdd.voucher.physical.goods.send" }

func (r *PddVoucherPhysicalGoodsSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "out_biz_no", r.OutBizNo)
	pop.SetParam(m, "voucher_list", r.VoucherList)
	pop.SetParam(m, "logistics_type", r.LogisticsType)
	pop.SetParam(m, "recipient", r.Recipient)
	pop.SetParam(m, "recipient_mobile", r.RecipientMobile)
	pop.SetParam(m, "recipient_address", r.RecipientAddress)
	pop.SetParam(m, "logistics_no", r.LogisticsNo)
	pop.SetParam(m, "logistics_company_id", r.LogisticsCompanyId)
	pop.SetParam(m, "logistics_company", r.LogisticsCompany)
	return m
}

type PddVoucherPhysicalGoodsSendRequestVoucherListItem struct {
	VoucherId *string `json:"voucher_id,omitempty"`
	VoucherNo *string `json:"voucher_no,omitempty"`
}
