package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherVoucherComplainRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	OutBizNo *string `json:"out_biz_no,omitempty"`
	VoucherList []PddVoucherVoucherComplainRequestVoucherListItem `json:"voucher_list,omitempty"`
	ComplainUser *string `json:"complain_user,omitempty"`
	ComplainUserMobile *string `json:"complain_user_mobile,omitempty"`
	ComplainContent *string `json:"complain_content,omitempty"`
	ComplainAttachmentList []*string `json:"complain_attachment_list,omitempty"`
	ComplainType *int `json:"complain_type,omitempty"`
}

func (r *PddVoucherVoucherComplainRequest) GetType() string { return "pdd.voucher.voucher.complain" }

func (r *PddVoucherVoucherComplainRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "out_biz_no", r.OutBizNo)
	pop.SetParam(m, "voucher_list", r.VoucherList)
	pop.SetParam(m, "complain_user", r.ComplainUser)
	pop.SetParam(m, "complain_user_mobile", r.ComplainUserMobile)
	pop.SetParam(m, "complain_content", r.ComplainContent)
	pop.SetParam(m, "complain_attachment_list", r.ComplainAttachmentList)
	pop.SetParam(m, "complain_type", r.ComplainType)
	return m
}

type PddVoucherVoucherComplainRequestVoucherListItem struct {
	VoucherId *string `json:"voucher_id,omitempty"`
	VoucherNo *string `json:"voucher_no,omitempty"`
}
