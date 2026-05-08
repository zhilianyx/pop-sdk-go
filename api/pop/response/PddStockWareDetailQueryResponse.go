package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareDetailQueryResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *PddStockWareDetailQueryResponseOpenApiResponse `json:"open_api_response,omitempty"`
}

type PddStockWareDetailQueryResponseOpenApiResponse struct {
	Color *string `json:"color,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
	GrossWeight *int `json:"gross_weight,omitempty"`
	Height *int `json:"height,omitempty"`
	Id *int64 `json:"id,omitempty"`
	Length *int `json:"length,omitempty"`
	NetWeight *int `json:"net_weight,omitempty"`
	Note *string `json:"note,omitempty"`
	Packing *string `json:"packing,omitempty"`
	Price *int `json:"price,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	ServiceQuality *int `json:"service_quality,omitempty"`
	TareWeight *int `json:"tare_weight,omitempty"`
	Type *int `json:"type,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
	Volume *int `json:"volume,omitempty"`
	WareInfos []PddStockWareDetailQueryResponseOpenApiResponseWareInfosItem `json:"ware_infos,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareSkus []PddStockWareDetailQueryResponseOpenApiResponseWareSkusItem `json:"ware_skus,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
	Weight *int `json:"weight,omitempty"`
	Width *int `json:"width,omitempty"`
}

type PddStockWareDetailQueryResponseOpenApiResponseWareInfosItem struct {
	WareId *int64 `json:"ware_id,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareQuantity *int64 `json:"ware_quantity,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
}

type PddStockWareDetailQueryResponseOpenApiResponseWareSkusItem struct {
	ExistWare *bool `json:"exist_ware,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	IsOnsale *bool `json:"is_onsale,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	Specs []PddStockWareDetailQueryResponseOpenApiResponseWareSkusItemSpecsItem `json:"specs,omitempty"`
	WareId *int64 `json:"ware_id,omitempty"`
}

type PddStockWareDetailQueryResponseOpenApiResponseWareSkusItemSpecsItem struct {
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecKey *string `json:"spec_key,omitempty"`
	SpecValue *string `json:"spec_value,omitempty"`
}
