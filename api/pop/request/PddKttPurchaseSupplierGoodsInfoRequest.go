package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseSupplierGoodsInfoRequest struct {
	pop.BaseRequest
	Request *PddKttPurchaseSupplierGoodsInfoRequestRequest `json:"request,omitempty"`
}

func (r *PddKttPurchaseSupplierGoodsInfoRequest) GetType() string { return "pdd.ktt.purchase.supplier.goods.info" }

func (r *PddKttPurchaseSupplierGoodsInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKttPurchaseSupplierGoodsInfoRequestRequest struct {
	GoodsFrontStatus *int `json:"goods_front_status,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}
