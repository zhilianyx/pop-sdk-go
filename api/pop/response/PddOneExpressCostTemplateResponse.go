package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOneExpressCostTemplateResponse struct {
	pop.PopBaseResponse
	OneExpressCostTemplateResponse *PddOneExpressCostTemplateResponseOneExpressCostTemplateResponse `json:"one_express_cost_template_response,omitempty"`
}

type PddOneExpressCostTemplateResponseOneExpressCostTemplateResponse struct {
	ProvinceId *int `json:"province_id,omitempty"`
	CityId *int `json:"city_id,omitempty"`
	DistrictId *int `json:"district_id,omitempty"`
	AdditionalServiceType *int `json:"additional_service_type,omitempty"`
	SfFreeType *int `json:"sf_free_type,omitempty"`
	CostTemplateList []PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseCostTemplateListItem `json:"cost_template_list,omitempty"`
	TemplateId *int64 `json:"template_id,omitempty"`
	TemplateName *string `json:"template_name,omitempty"`
	CostType *int `json:"cost_type,omitempty"`
	FreeDeliverHouse *bool `json:"free_deliver_house,omitempty"`
	FreeDeliverHouseAreaList []PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseFreeDeliverHouseAreaListItem `json:"free_deliver_house_area_list,omitempty"`
	FreeProvinceList []PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseFreeProvinceListItem `json:"free_province_list,omitempty"`
}

type PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseCostTemplateListItem struct {
	CostProvinceList []PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseCostTemplateListItemCostProvinceListItem `json:"cost_province_list,omitempty"`
	FirstStandard *int64 `json:"first_standard,omitempty"`
	FirstCost *int64 `json:"first_cost,omitempty"`
	AddStandard *int64 `json:"add_standard,omitempty"`
	AddCost *int64 `json:"add_cost,omitempty"`
	IsHaveFreeMinCount *bool `json:"is_have_free_min_count,omitempty"`
	HaveFreeMinCount *int64 `json:"have_free_min_count,omitempty"`
	IsHaveFreeMinAmount *bool `json:"is_have_free_min_amount,omitempty"`
	HaveFreeMinAmount *int64 `json:"have_free_min_amount,omitempty"`
}

type PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseCostTemplateListItemCostProvinceListItem struct {
	Province *string `json:"province,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
}

type PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseFreeDeliverHouseAreaListItem struct {
	TownId *int `json:"town_id,omitempty"`
	CityId *int `json:"city_id,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	Province *string `json:"province,omitempty"`
	City *string `json:"city,omitempty"`
	Town *string `json:"town,omitempty"`
}

type PddOneExpressCostTemplateResponseOneExpressCostTemplateResponseFreeProvinceListItem struct {
	ProvinceId *int64 `json:"province_id,omitempty"`
	Province *string `json:"province,omitempty"`
}
