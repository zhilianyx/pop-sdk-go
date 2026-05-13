package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsPriceCheckResponse struct {
	pop.PopBaseResponse
	GoodsidPriceCheckResponse *PddGoodsPriceCheckResponseGoodsidPriceCheckResponse `json:"goodsid_price_check_response,omitempty"`
}

type PddGoodsPriceCheckResponseGoodsidPriceCheckResponse struct {
	Result *int64 `json:"result,omitempty"`
}
