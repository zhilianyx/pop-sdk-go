package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGroupQueryStatusResponse struct {
	pop.PopBaseResponse
	Response *PddKttGroupQueryStatusResponseResponse `json:"response,omitempty"`
}

type PddKttGroupQueryStatusResponseResponse struct {
	ActivityNo *string `json:"activity_no,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	GoodsList []PddKttGroupQueryStatusResponseResponseGoodsListItem `json:"goods_list,omitempty"`
	QrCodeUrl *string `json:"qr_code_url,omitempty"`
	Status *int `json:"status,omitempty"`
}

type PddKttGroupQueryStatusResponseResponseGoodsListItem struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	SkuList []PddKttGroupQueryStatusResponseResponseGoodsListItemSkuListItem `json:"sku_list,omitempty"`
}

type PddKttGroupQueryStatusResponseResponseGoodsListItemSkuListItem struct {
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SpecIdList []*int64 `json:"spec_id_list,omitempty"`
}
