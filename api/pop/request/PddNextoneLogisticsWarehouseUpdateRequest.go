package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddNextoneLogisticsWarehouseUpdateRequest struct {
	pop.BaseRequest
	Request *PddNextoneLogisticsWarehouseUpdateRequestRequest `json:"request,omitempty"`
}

func (r *PddNextoneLogisticsWarehouseUpdateRequest) GetType() string { return "pdd.nextone.logistics.warehouse.update" }

func (r *PddNextoneLogisticsWarehouseUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddNextoneLogisticsWarehouseUpdateRequestRequest struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	OperateTime *int64 `json:"operate_time,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ReverseLogisticsId *int `json:"reverse_logistics_id,omitempty"`
	ReverseTrackingNumber *string `json:"reverse_tracking_number,omitempty"`
	WarehouseStatus *int `json:"warehouse_status,omitempty"`
}
