package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddNextoneLogisticsWarehouseUpdateResponse struct {
	pop.PopBaseResponse
	Response *PddNextoneLogisticsWarehouseUpdateResponseResponse `json:"response,omitempty"`
}

type PddNextoneLogisticsWarehouseUpdateResponseResponse struct {
	Result *PddNextoneLogisticsWarehouseUpdateResponseResponseResult `json:"result,omitempty"`
}

type PddNextoneLogisticsWarehouseUpdateResponseResponseResult struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
