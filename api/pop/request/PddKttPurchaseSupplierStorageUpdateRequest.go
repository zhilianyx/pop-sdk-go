package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseSupplierStorageUpdateRequest struct {
	pop.BaseRequest
	Request *PddKttPurchaseSupplierStorageUpdateRequestRequest `json:"request,omitempty"`
}

func (r *PddKttPurchaseSupplierStorageUpdateRequest) GetType() string { return "pdd.ktt.purchase.supplier.storage.update" }

func (r *PddKttPurchaseSupplierStorageUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKttPurchaseSupplierStorageUpdateRequestRequest struct {
	SingleSkuStorageModifyInfo *PddKttPurchaseSupplierStorageUpdateRequestRequestSingleSkuStorageModifyInfo `json:"single_sku_storage_modify_info,omitempty"`
}

type PddKttPurchaseSupplierStorageUpdateRequestRequestSingleSkuStorageModifyInfo struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	TotalQuantity *int64 `json:"total_quantity,omitempty"`
}
