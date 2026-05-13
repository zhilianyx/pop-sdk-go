package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudLogisticsOnlineSendRequest struct {
	pop.BaseRequest
	ExtParam *string `json:"ext_param,omitempty"`
	ExtToken *string `json:"ext_token,omitempty"`
	Feature *string `json:"feature,omitempty"`
	LogisticsId *int64 `json:"logistics_id,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	RedeliveryType *int `json:"redelivery_type,omitempty"`
	RefundAddressId *string `json:"refund_address_id,omitempty"`
	SequenceId *int `json:"sequence_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
	ShipInfoList []PddCloudLogisticsOnlineSendRequestShipInfoListItem `json:"ship_info_list,omitempty"`
}

func (r *PddCloudLogisticsOnlineSendRequest) GetType() string { return "pdd.cloud.logistics.online.send" }

func (r *PddCloudLogisticsOnlineSendRequest) GetPlatform() int { return 1 }

func (r *PddCloudLogisticsOnlineSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ext_param", r.ExtParam)
	pop.SetParam(m, "ext_token", r.ExtToken)
	pop.SetParam(m, "feature", r.Feature)
	pop.SetParam(m, "logistics_id", r.LogisticsId)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "redelivery_type", r.RedeliveryType)
	pop.SetParam(m, "refund_address_id", r.RefundAddressId)
	pop.SetParam(m, "sequence_id", r.SequenceId)
	pop.SetParam(m, "tracking_number", r.TrackingNumber)
	pop.SetParam(m, "ship_info_list", r.ShipInfoList)
	return m
}

type PddCloudLogisticsOnlineSendRequestShipInfoListItem struct {
	Type *int `json:"type,omitempty"`
	Url *string `json:"url,omitempty"`
}
