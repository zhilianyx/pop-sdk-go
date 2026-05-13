package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsLogisticsTemplateGetResponse struct {
	pop.PopBaseResponse
	GoodsLogisticsTemplateGetResponse *PddGoodsLogisticsTemplateGetResponseGoodsLogisticsTemplateGetResponse `json:"goods_logistics_template_get_response,omitempty"`
}

type PddGoodsLogisticsTemplateGetResponseGoodsLogisticsTemplateGetResponse struct {
	LogisticsTemplateList []PddGoodsLogisticsTemplateGetResponseGoodsLogisticsTemplateGetResponseLogisticsTemplateListItem `json:"logistics_template_list,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddGoodsLogisticsTemplateGetResponseGoodsLogisticsTemplateGetResponseLogisticsTemplateListItem struct {
	CostType *int `json:"cost_type,omitempty"`
	LastUpdatedTime *int `json:"last_updated_time,omitempty"`
	TemplateId *int64 `json:"template_id,omitempty"`
	TemplateName *string `json:"template_name,omitempty"`
}
