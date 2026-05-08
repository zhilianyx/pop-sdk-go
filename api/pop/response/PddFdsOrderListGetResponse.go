package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFdsOrderListGetResponse struct {
	pop.PopBaseResponse
	PddFdsOrderListGetResponse *PddFdsOrderListGetResponseInnerPddFdsOrderListGetResponse `json:"pdd_fds_order_list_get_response,omitempty"`
}

type PddFdsOrderListGetResponseInnerPddFdsOrderListGetResponse struct {
	OrderList []PddFdsOrderListGetResponseInnerPddFdsOrderListGetResponseOrderListItem `json:"order_list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddFdsOrderListGetResponseInnerPddFdsOrderListGetResponseOrderListItem struct {
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	AllowTime *int64 `json:"allow_time,omitempty"`
	City *string `json:"city,omitempty"`
	District *string `json:"district,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	GoodsSpec *string `json:"goods_spec,omitempty"`
	MallMaskId *string `json:"mall_mask_id,omitempty"`
	MallMaskName *string `json:"mall_mask_name,omitempty"`
	OrderMaskSn *string `json:"order_mask_sn,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	ProductPrice *int `json:"product_price,omitempty"`
	ProductSn *string `json:"product_sn,omitempty"`
	Province *string `json:"province,omitempty"`
	ReceiverId *string `json:"receiver_id,omitempty"`
	Remark *string `json:"remark,omitempty"`
	ReturnStatus *int `json:"return_status,omitempty"`
	SfOnly *int `json:"sf_only,omitempty"`
	Status *int `json:"status,omitempty"`
}
