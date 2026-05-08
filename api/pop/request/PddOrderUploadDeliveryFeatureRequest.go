package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderUploadDeliveryFeatureRequest struct {
	pop.BaseRequest
	DeviceSnImageList []*string `json:"device_sn_image_list,omitempty"`
	DeviceSnList []*string `json:"device_sn_list,omitempty"`
	Imei2List []*string `json:"imei2_list,omitempty"`
	ImeiList []*string `json:"imei_list,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderUploadDeliveryFeatureRequest) GetType() string { return "pdd.order.upload.delivery.feature" }

func (r *PddOrderUploadDeliveryFeatureRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "device_sn_image_list", r.DeviceSnImageList)
	pop.SetParam(m, "device_sn_list", r.DeviceSnList)
	pop.SetParam(m, "imei2_list", r.Imei2List)
	pop.SetParam(m, "imei_list", r.ImeiList)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
