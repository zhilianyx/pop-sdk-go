package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWmsOrderStateNotifyRequest struct {
	pop.BaseRequest
	Request *PddWmsOrderStateNotifyRequestRequest `json:"request,omitempty"`
}

func (r *PddWmsOrderStateNotifyRequest) GetType() string { return "pdd.wms.order.state.notify" }

func (r *PddWmsOrderStateNotifyRequest) GetPlatform() int { return 1 }

func (r *PddWmsOrderStateNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddWmsOrderStateNotifyRequestRequest struct {
	MallId *string `json:"mallId,omitempty"`
	Order *PddWmsOrderStateNotifyRequestRequestOrder `json:"order,omitempty"`
	OrderLines []PddWmsOrderStateNotifyRequestRequestOrderLinesItem `json:"orderLines,omitempty"`
	OwnerCode *string `json:"ownerCode,omitempty"`
	Process *PddWmsOrderStateNotifyRequestRequestProcess `json:"process,omitempty"`
	ProviderCode *string `json:"providerCode,omitempty"`
}

type PddWmsOrderStateNotifyRequestRequestOrder struct {
	OrderCode *string `json:"orderCode,omitempty"`
	OrderType *string `json:"orderType,omitempty"`
	WarehouseCode *string `json:"warehouseCode,omitempty"`
	WmsOubOrderId *string `json:"wmsOubOrderId,omitempty"`
}

type PddWmsOrderStateNotifyRequestRequestOrderLinesItem struct {
	Quantity *int64 `json:"quantity,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
	ShipName *string `json:"shipName,omitempty"`
	WareName *string `json:"wareName,omitempty"`
	WareSn *string `json:"wareSn,omitempty"`
	WaybillNo *string `json:"waybillNo,omitempty"`
	InventoryType *string `json:"inventoryType,omitempty"`
}

type PddWmsOrderStateNotifyRequestRequestProcess struct {
	OperateInfo *string `json:"operateInfo,omitempty"`
	OperateTime *string `json:"operateTime,omitempty"`
	ProcessStatus *string `json:"processStatus,omitempty"`
	Remark *string `json:"remark,omitempty"`
}
