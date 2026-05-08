package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCatRuleGetResponse struct {
	pop.PopBaseResponse
	CatRuleGetResponse *PddGoodsCatRuleGetResponseCatRuleGetResponse `json:"cat_rule_get_response,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponse struct {
	GoodsPropertiesRule *PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRule `json:"goods_properties_rule,omitempty"`
	GoodsServiceRule *PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsServiceRule `json:"goods_service_rule,omitempty"`
	GoodsSkuRule *PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsSkuRule `json:"goods_sku_rule,omitempty"`
	SpuRule *PddGoodsCatRuleGetResponseCatRuleGetResponseSpuRule `json:"spu_rule,omitempty"`
	TwoPiecesDiscountRule *PddGoodsCatRuleGetResponseCatRuleGetResponseTwoPiecesDiscountRule `json:"two_pieces_discount_rule,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRule struct {
	ChooseAllQualifySpec *bool `json:"choose_all_qualify_spec,omitempty"`
	InputMaxSpecNum *int64 `json:"input_max_spec_num,omitempty"`
	Properties []PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItem `json:"properties,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItem struct {
	CanNote *bool `json:"can_note,omitempty"`
	ChooseMaxNum *int `json:"choose_max_num,omitempty"`
	InputMaxNum *int `json:"input_max_num,omitempty"`
	IsImportant *bool `json:"is_important,omitempty"`
	IsSale *bool `json:"is_sale,omitempty"`
	IsSku *bool `json:"is_sku,omitempty"`
	MaxValue *string `json:"max_value,omitempty"`
	MinValue *string `json:"min_value,omitempty"`
	Name *string `json:"name,omitempty"`
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	PropertyValueType *int `json:"property_value_type,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	Required *bool `json:"required,omitempty"`
	RequiredRule *string `json:"required_rule,omitempty"`
	RequiredRuleType *int `json:"required_rule_type,omitempty"`
	ShowCondition []PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItemShowConditionItem `json:"show_condition,omitempty"`
	ValuePrecision *int `json:"value_precision,omitempty"`
	ValueUnit []*string `json:"value_unit,omitempty"`
	Values []PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItemValuesItem `json:"values,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItemShowConditionItem struct {
	ParentRefPid *int64 `json:"parent_ref_pid,omitempty"`
	ParentVids []*int64 `json:"parent_vids,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItemValuesItem struct {
	ExtendInfo *string `json:"extend_info,omitempty"`
	Group *PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItemValuesItemGroup `json:"group,omitempty"`
	ParentVids []*int64 `json:"parent_vids,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsPropertiesRulePropertiesItemValuesItemGroup struct {
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsServiceRule struct {
	GoodsTypeList []*int `json:"goods_type_list,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsServiceRuleGoodsServiceRuleMapValue struct {
	BadClaimRule *int `json:"bad_claim_rule,omitempty"`
	CanSelectDeliveryType *bool `json:"can_select_delivery_type,omitempty"`
	DeliveryOneDayRule *int `json:"delivery_one_day_rule,omitempty"`
	FoltRule *int `json:"folt_rule,omitempty"`
	LackOfWeightClaimRule *int `json:"lack_of_weight_claim_rule,omitempty"`
	PrivacyDeliveryRule *int `json:"privacy_delivery_rule,omitempty"`
	QuanGuoLianBaoRule *int `json:"quan_guo_lian_bao_rule,omitempty"`
	RefundableRule *int `json:"refundable_rule,omitempty"`
	ShipmentLimitSecondList []*int `json:"shipment_limit_second_list,omitempty"`
	ZhiHuanBuXiuRule *int `json:"zhi_huan_bu_xiu_rule,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseGoodsSkuRule struct {
	PriceRangeRatio *float64 `json:"price_range_ratio,omitempty"`
	SpecNumLimit *int `json:"spec_num_limit,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseSpuRule struct {
	ControlType *int `json:"control_type,omitempty"`
	KeyProp []PddGoodsCatRuleGetResponseCatRuleGetResponseSpuRuleKeyPropItem `json:"key_prop,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseSpuRuleKeyPropItem struct {
	Pname *string `json:"pname,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
}

type PddGoodsCatRuleGetResponseCatRuleGetResponseTwoPiecesDiscountRule struct {
	IfMustTwoPiecesDiscount *bool `json:"if_must_two_pieces_discount,omitempty"`
	MaxTwoPiecesDiscount *int `json:"max_two_pieces_discount,omitempty"`
	MinTwoPiecesDiscount *int `json:"min_two_pieces_discount,omitempty"`
	RecommendTwoPiecesDiscount *int `json:"recommend_two_pieces_discount,omitempty"`
}
