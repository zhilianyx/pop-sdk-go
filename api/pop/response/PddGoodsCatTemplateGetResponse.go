package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCatTemplateGetResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *PddGoodsCatTemplateGetResponseOpenApiResponse `json:"open_api_response,omitempty"`
}

type PddGoodsCatTemplateGetResponseOpenApiResponse struct {
	ChooseAllQualifySpec *bool `json:"choose_all_qualify_spec,omitempty"`
	Id *int64 `json:"id,omitempty"`
	InputMaxSpecNum *int64 `json:"input_max_spec_num,omitempty"`
	IsSingleItem *bool `json:"is_single_item,omitempty"`
	MaxSkuNum *int64 `json:"max_sku_num,omitempty"`
	Properties []PddGoodsCatTemplateGetResponseOpenApiResponsePropertiesItem `json:"properties,omitempty"`
	SingleSpecValueNum *int64 `json:"single_spec_value_num,omitempty"`
}

type PddGoodsCatTemplateGetResponseOpenApiResponsePropertiesItem struct {
	CanNote *bool `json:"can_note,omitempty"`
	ChooseMaxNum *int `json:"choose_max_num,omitempty"`
	ControlType *int `json:"control_type,omitempty"`
	Feature *int `json:"feature,omitempty"`
	Id *int64 `json:"id,omitempty"`
	InputMaxNum *int `json:"input_max_num,omitempty"`
	IsConditionShow *bool `json:"is_condition_show,omitempty"`
	IsKey *bool `json:"is_key,omitempty"`
	IsParent *bool `json:"is_parent,omitempty"`
	IsSale *bool `json:"is_sale,omitempty"`
	MaxValue *string `json:"max_value,omitempty"`
	MinValue *string `json:"min_value,omitempty"`
	Name *string `json:"name,omitempty"`
	NameAlias *string `json:"name_alias,omitempty"`
	ParentId *int64 `json:"parent_id,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	Required *bool `json:"required,omitempty"`
	RequiredRule *string `json:"required_rule,omitempty"`
	RequiredRuleType *int `json:"required_rule_type,omitempty"`
	ShowOnlyStandard *bool `json:"show_only_standard,omitempty"`
	ShowVids []*int64 `json:"show_vids,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	Values []PddGoodsCatTemplateGetResponseOpenApiResponsePropertiesItemValuesItem `json:"values,omitempty"`
	ValuePrecision *int `json:"value_precision,omitempty"`
	ValueType *int `json:"value_type,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
}

type PddGoodsCatTemplateGetResponseOpenApiResponsePropertiesItemValuesItem struct {
	ExtendInfo *string `json:"extend_info,omitempty"`
	Group *PddGoodsCatTemplateGetResponseOpenApiResponsePropertiesItemValuesItemGroup `json:"group,omitempty"`
	IsParent *bool `json:"is_parent,omitempty"`
	ParentVids []*int64 `json:"parent_vids,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddGoodsCatTemplateGetResponseOpenApiResponsePropertiesItemValuesItemGroup struct {
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}
