package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWmsOrderstateSyncRequest struct {
	pop.BaseRequest
	Request *PddWmsOrderstateSyncRequestRequest `json:"request,omitempty"`
}

func (r *PddWmsOrderstateSyncRequest) GetType() string { return "pdd.wms.orderstate.sync" }

func (r *PddWmsOrderstateSyncRequest) GetPlatform() int { return 1 }

func (r *PddWmsOrderstateSyncRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddWmsOrderstateSyncRequestRequest struct {
	MallId *int64 `json:"mallId,omitempty"`
	Order *PddWmsOrderstateSyncRequestRequestOrder `json:"order,omitempty"`
	OrderLines []PddWmsOrderstateSyncRequestRequestOrderLinesItem `json:"orderLines,omitempty"`
	OwnerCode *string `json:"ownerCode,omitempty"`
	Process *PddWmsOrderstateSyncRequestRequestProcess `json:"process,omitempty"`
}

type PddWmsOrderstateSyncRequestRequestOrder struct {
	OrderCode *string `json:"orderCode,omitempty"`
	OrderType *string `json:"orderType,omitempty"`
	WarehouseCode *string `json:"warehouseCode,omitempty"`
	WmsInbOrderId *string `json:"wmsInbOrderId,omitempty"`
}

type PddWmsOrderstateSyncRequestRequestOrderLinesItem struct {
	InventoryType *string `json:"inventoryType,omitempty"`
	Quantity *string `json:"quantity,omitempty"`
	WareSn *string `json:"wareSn,omitempty"`
}

type PddWmsOrderstateSyncRequestRequestProcess struct {
	OperateInfo *string `json:"operateInfo,omitempty"`
	OperateTime *string `json:"operateTime,omitempty"`
	ProcessStatus *string `json:"processStatus,omitempty"`
	Remark *string `json:"remark,omitempty"`
}
