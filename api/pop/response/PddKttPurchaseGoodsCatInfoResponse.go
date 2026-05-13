package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseGoodsCatInfoResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseGoodsCatInfoResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseGoodsCatInfoResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseGoodsCatInfoResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseGoodsCatInfoResponseResponseResult struct {
	CategoryList []PddKttPurchaseGoodsCatInfoResponseResponseResultCategoryListItem `json:"category_list,omitempty"`
}

type PddKttPurchaseGoodsCatInfoResponseResponseResultCategoryListItem struct {
	CategoryId *int `json:"category_id,omitempty"`
	CategoryName *string `json:"category_name,omitempty"`
	GoodsPropertyList []PddKttPurchaseGoodsCatInfoResponseResponseResultCategoryListItemGoodsPropertyListItem `json:"goods_property_list,omitempty"`
	Remark *string `json:"remark,omitempty"`
}

type PddKttPurchaseGoodsCatInfoResponseResponseResultCategoryListItemGoodsPropertyListItem struct {
	IsRequired *bool `json:"is_required,omitempty"`
	Name *string `json:"name,omitempty"`
	Values []*string `json:"values,omitempty"`
}
