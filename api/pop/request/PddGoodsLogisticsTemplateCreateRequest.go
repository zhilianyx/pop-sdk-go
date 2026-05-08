package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsLogisticsTemplateCreateRequest struct {
	pop.BaseRequest
	CostTemplateList []PddGoodsLogisticsTemplateCreateRequestCostTemplateListItem `json:"cost_template_list,omitempty"`
	FreeProvinceList []PddGoodsLogisticsTemplateCreateRequestFreeProvinceListItem `json:"free_province_list,omitempty"`
	CostType *int `json:"cost_type,omitempty"`
	TemplateName *string `json:"template_name,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	CityId *int `json:"city_id,omitempty"`
	DistrictId *int `json:"district_id,omitempty"`
}

func (r *PddGoodsLogisticsTemplateCreateRequest) GetType() string { return "pdd.goods.logistics.template.create" }

func (r *PddGoodsLogisticsTemplateCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cost_template_list", r.CostTemplateList)
	pop.SetParam(m, "free_province_list", r.FreeProvinceList)
	pop.SetParam(m, "cost_type", r.CostType)
	pop.SetParam(m, "template_name", r.TemplateName)
	pop.SetParam(m, "province_id", r.ProvinceId)
	pop.SetParam(m, "city_id", r.CityId)
	pop.SetParam(m, "district_id", r.DistrictId)
	return m
}

type PddGoodsLogisticsTemplateCreateRequestCostTemplateListItem struct {
	FirstStandard *int64 `json:"first_standard,omitempty"`
	FirstCost *int64 `json:"first_cost,omitempty"`
	AddStandard *int64 `json:"add_standard,omitempty"`
	AddCost *int64 `json:"add_cost,omitempty"`
	IsHaveFreeMinCount *bool `json:"is_have_free_min_count,omitempty"`
	HaveFreeMinCount *int `json:"have_free_min_count,omitempty"`
	IsHaveFreeMinAmount *bool `json:"is_have_free_min_amount,omitempty"`
	HaveFreeMinAmount *int64 `json:"have_free_min_amount,omitempty"`
	CostProvinceList []PddGoodsLogisticsTemplateCreateRequestCostTemplateListItemCostProvinceListItem `json:"cost_province_list,omitempty"`
}

type PddGoodsLogisticsTemplateCreateRequestCostTemplateListItemCostProvinceListItem struct {
	ProvinceId *int `json:"province_id,omitempty"`
}

type PddGoodsLogisticsTemplateCreateRequestFreeProvinceListItem struct {
	ProvinceId *int `json:"province_id,omitempty"`
}
