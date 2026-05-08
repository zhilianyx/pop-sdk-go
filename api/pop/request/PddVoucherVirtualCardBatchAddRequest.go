package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherVirtualCardBatchAddRequest struct {
	pop.BaseRequest
	Data *PddVoucherVirtualCardBatchAddRequestData `json:"data,omitempty"`
}

func (r *PddVoucherVirtualCardBatchAddRequest) GetType() string { return "pdd.voucher.virtual.card.batch.add" }

func (r *PddVoucherVirtualCardBatchAddRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "data", r.Data)
	return m
}

type PddVoucherVirtualCardBatchAddRequestData struct {
	ChargeAddress *string `json:"chargeAddress,omitempty"`
	DataList []PddVoucherVirtualCardBatchAddRequestDataDataListItem `json:"dataList,omitempty"`
	GoodsId *int64 `json:"goodsId,omitempty"`
	SkuId *int64 `json:"skuId,omitempty"`
}

type PddVoucherVirtualCardBatchAddRequestDataDataListItem struct {
	CardNo *string `json:"cardNo,omitempty"`
	EncryptPassword *string `json:"encryptPassword,omitempty"`
}
