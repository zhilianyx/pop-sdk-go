package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWmsInborderFulfilledRequest struct {
	pop.BaseRequest
	Request *PddWmsInborderFulfilledRequestRequest `json:"request,omitempty"`
}

func (r *PddWmsInborderFulfilledRequest) GetType() string { return "pdd.wms.inborder.fulfilled" }

func (r *PddWmsInborderFulfilledRequest) GetPlatform() int { return 1 }

func (r *PddWmsInborderFulfilledRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddWmsInborderFulfilledRequestRequest struct {
	InbOrder *PddWmsInborderFulfilledRequestRequestInbOrder `json:"inbOrder,omitempty"`
	MallId *int64 `json:"mallId,omitempty"`
	OrderLines []PddWmsInborderFulfilledRequestRequestOrderLinesItem `json:"orderLines,omitempty"`
	OwnerCode *string `json:"ownerCode,omitempty"`
}

type PddWmsInborderFulfilledRequestRequestInbOrder struct {
	InbOrderCode *string `json:"inbOrderCode,omitempty"`
	OperateTime *string `json:"operateTime,omitempty"`
	OrderType *string `json:"orderType,omitempty"`
	Status *string `json:"status,omitempty"`
	WarehouseCode *string `json:"warehouseCode,omitempty"`
}

type PddWmsInborderFulfilledRequestRequestOrderLinesItem struct {
	ActualReceiveQuantity *string `json:"actualReceiveQuantity,omitempty"`
	BatchNo *string `json:"batchNo,omitempty"`
	InventoryType *string `json:"inventoryType,omitempty"`
	WareSn *string `json:"wareSn,omitempty"`
}
