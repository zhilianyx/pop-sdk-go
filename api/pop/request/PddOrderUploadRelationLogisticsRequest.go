package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderUploadRelationLogisticsRequest struct {
	pop.BaseRequest
	ExtraTrackList []PddOrderUploadRelationLogisticsRequestExtraTrackListItem `json:"extra_track_list,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderUploadRelationLogisticsRequest) GetType() string { return "pdd.order.upload.relation.logistics" }

func (r *PddOrderUploadRelationLogisticsRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "extra_track_list", r.ExtraTrackList)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}

type PddOrderUploadRelationLogisticsRequestExtraTrackListItem struct {
	ShippingId *int `json:"shipping_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}
