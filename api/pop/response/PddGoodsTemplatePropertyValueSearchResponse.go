package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsTemplatePropertyValueSearchResponse struct {
	pop.PopBaseResponse
	GoodsTemplatePropValSearchResponse *PddGoodsTemplatePropertyValueSearchResponseGoodsTemplatePropValSearchResponse `json:"goods_template_prop_val_search_response,omitempty"`
}

type PddGoodsTemplatePropertyValueSearchResponseGoodsTemplatePropValSearchResponse struct {
	List []PddGoodsTemplatePropertyValueSearchResponseGoodsTemplatePropValSearchResponseListItem `json:"list,omitempty"`
}

type PddGoodsTemplatePropertyValueSearchResponseGoodsTemplatePropValSearchResponseListItem struct {
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}
