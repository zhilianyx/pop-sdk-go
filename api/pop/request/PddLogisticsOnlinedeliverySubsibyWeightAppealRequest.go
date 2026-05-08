package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliverySubsibyWeightAppealRequest struct {
	pop.BaseRequest
	AcceptPddWeight *bool `json:"acceptPddWeight,omitempty"`
	AppealImgUrlList []*string `json:"appealImgUrlList,omitempty"`
	AppealReason *string `json:"appealReason,omitempty"`
	AppealWeight *int `json:"appealWeight,omitempty"`
	BillDate *string `json:"billDate,omitempty"`
	BizBillType *int `json:"bizBillType,omitempty"`
	DeliveryReceiptSn *string `json:"deliveryReceiptSn,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
	WaybillCode *string `json:"waybillCode,omitempty"`
}

func (r *PddLogisticsOnlinedeliverySubsibyWeightAppealRequest) GetType() string { return "pdd.logistics.onlinedelivery.subsiby.weight.appeal" }

func (r *PddLogisticsOnlinedeliverySubsibyWeightAppealRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "acceptPddWeight", r.AcceptPddWeight)
	pop.SetParam(m, "appealImgUrlList", r.AppealImgUrlList)
	pop.SetParam(m, "appealReason", r.AppealReason)
	pop.SetParam(m, "appealWeight", r.AppealWeight)
	pop.SetParam(m, "billDate", r.BillDate)
	pop.SetParam(m, "bizBillType", r.BizBillType)
	pop.SetParam(m, "deliveryReceiptSn", r.DeliveryReceiptSn)
	pop.SetParam(m, "shipCode", r.ShipCode)
	pop.SetParam(m, "waybillCode", r.WaybillCode)
	return m
}
