package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsLogisticsTemplateCreateResponse struct {
	pop.PopBaseResponse
	GoodsLogisticsTemplateCreateResponse *PddGoodsLogisticsTemplateCreateResponseGoodsLogisticsTemplateCreateResponse `json:"goods_logistics_template_create_response,omitempty"`
}

type PddGoodsLogisticsTemplateCreateResponseGoodsLogisticsTemplateCreateResponse struct {
	TemplateId *int64 `json:"template_id,omitempty"`
}
