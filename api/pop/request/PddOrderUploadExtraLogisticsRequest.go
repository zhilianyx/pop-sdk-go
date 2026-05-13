package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderUploadExtraLogisticsRequest struct {
	pop.BaseRequest
	ExtraTrackList []PddOrderUploadExtraLogisticsRequestExtraTrackListItem `json:"extra_track_list,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ExtraTrackType *int `json:"extra_track_type,omitempty"`
}

func (r *PddOrderUploadExtraLogisticsRequest) GetType() string { return "pdd.order.upload.extra.logistics" }

func (r *PddOrderUploadExtraLogisticsRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "extra_track_list", r.ExtraTrackList)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "extra_track_type", r.ExtraTrackType)
	return m
}

type PddOrderUploadExtraLogisticsRequestExtraTrackListItem struct {
	ShippingId *int `json:"shipping_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}
