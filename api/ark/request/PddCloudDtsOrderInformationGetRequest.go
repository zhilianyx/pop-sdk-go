package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudDtsOrderInformationGetRequest struct {
	pop.BaseRequest
	ExtId *int64 `json:"ext_id,omitempty"`
	ExtendProps *string `json:"extend_props,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Token *string `json:"token,omitempty"`
}

func (r *PddCloudDtsOrderInformationGetRequest) GetType() string { return "pdd.cloud.dts.order.information.get" }

func (r *PddCloudDtsOrderInformationGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudDtsOrderInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ext_id", r.ExtId)
	pop.SetParam(m, "extend_props", r.ExtendProps)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "token", r.Token)
	return m
}
