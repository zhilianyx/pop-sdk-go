package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudRefundInformationGetRequest struct {
	pop.BaseRequest
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	ExtendProps *string `json:"extend_props,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddCloudRefundInformationGetRequest) GetType() string { return "pdd.cloud.refund.information.get" }

func (r *PddCloudRefundInformationGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudRefundInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "after_sales_id", r.AfterSalesId)
	pop.SetParam(m, "extend_props", r.ExtendProps)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
