package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWarrantyOrdersIncrementGetResponse struct {
	pop.PopBaseResponse
	Response *PddWarrantyOrdersIncrementGetResponseResponse `json:"response,omitempty"`
}

type PddWarrantyOrdersIncrementGetResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddWarrantyOrdersIncrementGetResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddWarrantyOrdersIncrementGetResponseResponseResult struct {
	TradeOrderInfos []PddWarrantyOrdersIncrementGetResponseResponseResultTradeOrderInfosItem `json:"trade_order_infos,omitempty"`
}

type PddWarrantyOrdersIncrementGetResponseResponseResultTradeOrderInfosItem struct {
	ActivationAt *int64 `json:"activation_at,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
	EncImeiList []*string `json:"enc_imei_list,omitempty"`
	EncSnList []*string `json:"enc_sn_list,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	Nums *int `json:"nums,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PeriodType *int `json:"period_type,omitempty"`
	PrimaryBrandName *string `json:"primary_brand_name,omitempty"`
	PrimaryGoodsName *string `json:"primary_goods_name,omitempty"`
	PrimaryReceiveAt *int64 `json:"primary_receive_at,omitempty"`
	PrimarySpec *string `json:"primary_spec,omitempty"`
	RangeType *int `json:"range_type,omitempty"`
	ServiceStatus *int `json:"service_status,omitempty"`
	ServiceType *int `json:"service_type,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
	PrimaryOrderSnEnc *string `json:"primary_order_sn_enc,omitempty"`
}
