package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseGoodsSupplierBrandInfoResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseGoodsSupplierBrandInfoResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseGoodsSupplierBrandInfoResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseGoodsSupplierBrandInfoResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseGoodsSupplierBrandInfoResponseResponseResult struct {
	BrandList []PddKttPurchaseGoodsSupplierBrandInfoResponseResponseResultBrandListItem `json:"brand_list,omitempty"`
}

type PddKttPurchaseGoodsSupplierBrandInfoResponseResponseResultBrandListItem struct {
	BrandLogo *string `json:"brand_logo,omitempty"`
	BrandName *string `json:"brand_name,omitempty"`
	BrandSn *string `json:"brand_sn,omitempty"`
}
