package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsLogisticsSerTemplateDetailResponse struct {
	pop.PopBaseResponse
	GoodsLogisticsSerTemplateDetailResponse *PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponse `json:"goods_logistics_ser_template_detail_response,omitempty"`
}

type PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponse struct {
	CatList []PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseCatListItem `json:"cat_list,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	PriceUnit *int `json:"price_unit,omitempty"`
	ServiceAreaList []PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseServiceAreaListItem `json:"service_area_list,omitempty"`
	TemplateId *string `json:"template_id,omitempty"`
	TemplateName *string `json:"template_name,omitempty"`
	TemplateType *int `json:"template_type,omitempty"`
}

type PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseCatListItem struct {
	CatId3 *int64 `json:"cat_id3,omitempty"`
	CatId4 *int64 `json:"cat_id4,omitempty"`
	CatName3 *string `json:"cat_name3,omitempty"`
	CatName4 *string `json:"cat_name4,omitempty"`
	List []PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseCatListItemListItem `json:"list,omitempty"`
}

type PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseCatListItemListItem struct {
	Content []PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseCatListItemListItemContentItem `json:"content,omitempty"`
	LimitType *int64 `json:"limit_type,omitempty"`
	MmsView *string `json:"mms_view,omitempty"`
	Value *int64 `json:"value,omitempty"`
}

type PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseCatListItemListItemContentItem struct {
	MaxPro *int64 `json:"max_pro,omitempty"`
	MinPro *int64 `json:"min_pro,omitempty"`
	Price *int64 `json:"price,omitempty"`
}

type PddGoodsLogisticsSerTemplateDetailResponseGoodsLogisticsSerTemplateDetailResponseServiceAreaListItem struct {
	CityId *int `json:"city_id,omitempty"`
	DistrictId *int `json:"district_id,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	Value *int `json:"value,omitempty"`
}
