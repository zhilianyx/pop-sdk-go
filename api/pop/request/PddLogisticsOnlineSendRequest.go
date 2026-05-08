package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlineSendRequest struct {
	pop.BaseRequest
	Feature *string `json:"feature,omitempty"`
	LogisticsId *int64 `json:"logistics_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	RedeliveryType *int `json:"redelivery_type,omitempty"`
	RefundAddressId *string `json:"refund_address_id,omitempty"`
	SequenceId *int `json:"sequence_id,omitempty"`
	ShipInfoList []PddLogisticsOnlineSendRequestShipInfoListItem `json:"ship_info_list,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

func (r *PddLogisticsOnlineSendRequest) GetType() string { return "pdd.logistics.online.send" }

func (r *PddLogisticsOnlineSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "feature", r.Feature)
	pop.SetParam(m, "logistics_id", r.LogisticsId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "redelivery_type", r.RedeliveryType)
	pop.SetParam(m, "refund_address_id", r.RefundAddressId)
	pop.SetParam(m, "sequence_id", r.SequenceId)
	pop.SetParam(m, "ship_info_list", r.ShipInfoList)
	pop.SetParam(m, "tracking_number", r.TrackingNumber)
	return m
}

type PddLogisticsOnlineSendRequestShipInfoListItem struct {
	Type *int `json:"type,omitempty"`
	Url *string `json:"url,omitempty"`
}
