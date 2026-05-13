package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseGoodsSupplierBrandInfoRequest struct {
	pop.BaseRequest
}

func (r *PddKttPurchaseGoodsSupplierBrandInfoRequest) GetType() string { return "pdd.ktt.purchase.goods.supplier.brand.info" }

func (r *PddKttPurchaseGoodsSupplierBrandInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
