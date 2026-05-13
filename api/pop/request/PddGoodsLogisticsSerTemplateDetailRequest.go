package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsLogisticsSerTemplateDetailRequest struct {
	pop.BaseRequest
	TemplateId *string `json:"template_id,omitempty"`
}

func (r *PddGoodsLogisticsSerTemplateDetailRequest) GetType() string { return "pdd.goods.logistics.ser.template.detail" }

func (r *PddGoodsLogisticsSerTemplateDetailRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "template_id", r.TemplateId)
	return m
}
