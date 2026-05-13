package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGroupCreateRequest struct {
	pop.BaseRequest
	EndTime *int64 `json:"end_time,omitempty"`
	GoodsList []PddKttGroupCreateRequestGoodsListItem `json:"goods_list,omitempty"`
	IsSavePreview *int `json:"is_save_preview,omitempty"`
	IsvNo *string `json:"isv_no,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
	Title *string `json:"title,omitempty"`
}

func (r *PddKttGroupCreateRequest) GetType() string { return "pdd.ktt.group.create" }

func (r *PddKttGroupCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_time", r.EndTime)
	pop.SetParam(m, "goods_list", r.GoodsList)
	pop.SetParam(m, "is_save_preview", r.IsSavePreview)
	pop.SetParam(m, "isv_no", r.IsvNo)
	pop.SetParam(m, "start_time", r.StartTime)
	pop.SetParam(m, "title", r.Title)
	return m
}

type PddKttGroupCreateRequestGoodsListItem struct {
	CategoryName *string `json:"category_name,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	LimitBuy *int `json:"limit_buy,omitempty"`
	MarketPrice *int64 `json:"market_price,omitempty"`
	PicUrlList []*string `json:"pic_url_list,omitempty"`
	SkuList []PddKttGroupCreateRequestGoodsListItemSkuListItem `json:"sku_list,omitempty"`
}

type PddKttGroupCreateRequestGoodsListItemSkuListItem struct {
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	PriceInFen *int64 `json:"price_in_fen,omitempty"`
	QuantityType *int `json:"quantity_type,omitempty"`
	SpecIdList []*int64 `json:"spec_id_list,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
	TotalQuantity *int64 `json:"total_quantity,omitempty"`
}
