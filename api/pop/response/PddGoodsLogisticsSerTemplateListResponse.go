package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsLogisticsSerTemplateListResponse struct {
	pop.PopBaseResponse
	GoodsLogisticsSerTemplateListResponse *PddGoodsLogisticsSerTemplateListResponseGoodsLogisticsSerTemplateListResponse `json:"goods_logistics_ser_template_list_response,omitempty"`
}

type PddGoodsLogisticsSerTemplateListResponseGoodsLogisticsSerTemplateListResponse struct {
	List []PddGoodsLogisticsSerTemplateListResponseGoodsLogisticsSerTemplateListResponseListItem `json:"list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddGoodsLogisticsSerTemplateListResponseGoodsLogisticsSerTemplateListResponseListItem struct {
	TemplateId *string `json:"template_id,omitempty"`
	TemplateName *string `json:"template_name,omitempty"`
	UpdateTime *int `json:"update_time,omitempty"`
	Using *int `json:"using,omitempty"`
}
