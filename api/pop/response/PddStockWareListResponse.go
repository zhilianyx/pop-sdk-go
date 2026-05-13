package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddStockWareListResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *PddStockWareListResponseOpenApiResponse `json:"open_api_response,omitempty"`
}

type PddStockWareListResponseOpenApiResponse struct {
	Total *int `json:"total,omitempty"`
	WareDetails []PddStockWareListResponseOpenApiResponseWareDetailsItem `json:"ware_details,omitempty"`
}

type PddStockWareListResponseOpenApiResponseWareDetailsItem struct {
	Id *int64 `json:"id,omitempty"`
	Type *int `json:"type,omitempty"`
	WareInfos []PddStockWareListResponseOpenApiResponseWareDetailsItemWareInfosItem `json:"ware_infos,omitempty"`
	WareSkus []PddStockWareListResponseOpenApiResponseWareDetailsItemWareSkusItem `json:"ware_skus,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	Note *string `json:"note,omitempty"`
	ServiceQuality *int `json:"service_quality,omitempty"`
	Volume *int `json:"volume,omitempty"`
	Length *int `json:"length,omitempty"`
	Width *int `json:"width,omitempty"`
	Height *int `json:"height,omitempty"`
	Weight *int `json:"weight,omitempty"`
	GrossWeight *int `json:"gross_weight,omitempty"`
	NetWeight *int `json:"net_weight,omitempty"`
	TareWeight *int `json:"tare_weight,omitempty"`
	Price *int `json:"price,omitempty"`
	Color *string `json:"color,omitempty"`
	Packing *string `json:"packing,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
}

type PddStockWareListResponseOpenApiResponseWareDetailsItemWareInfosItem struct {
	WareSn *string `json:"ware_sn,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareQuantity *int64 `json:"ware_quantity,omitempty"`
	WareId *int64 `json:"ware_id,omitempty"`
}

type PddStockWareListResponseOpenApiResponseWareDetailsItemWareSkusItem struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	WareId *int64 `json:"ware_id,omitempty"`
	ExistWare *bool `json:"exist_ware,omitempty"`
	IsOnsale *bool `json:"is_onsale,omitempty"`
	Specs []PddStockWareListResponseOpenApiResponseWareDetailsItemWareSkusItemSpecsItem `json:"specs,omitempty"`
}

type PddStockWareListResponseOpenApiResponseWareDetailsItemWareSkusItemSpecsItem struct {
	SpecKey *string `json:"spec_key,omitempty"`
	SpecValue *string `json:"spec_value,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
}
