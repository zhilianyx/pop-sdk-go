package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddStockWareInfoListResponse struct {
	pop.PopBaseResponse
	StockWareInfoListResponse *PddStockWareInfoListResponseStockWareInfoListResponse `json:"stock_ware_info_list_response,omitempty"`
}

type PddStockWareInfoListResponseStockWareInfoListResponse struct {
	WareList []PddStockWareInfoListResponseStockWareInfoListResponseWareListItem `json:"ware_list,omitempty"`
}

type PddStockWareInfoListResponseStockWareInfoListResponseWareListItem struct {
	WareSn *string `json:"ware_sn,omitempty"`
	WareId *int64 `json:"ware_id,omitempty"`
	IsDeleted *bool `json:"is_deleted,omitempty"`
}
