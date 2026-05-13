package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddSurveyQuerySpecialSurveyRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goodsId,omitempty"`
	OrderSn *string `json:"orderSn,omitempty"`
}

func (r *PddSurveyQuerySpecialSurveyRequest) GetType() string { return "pdd.survey.query.special.survey" }

func (r *PddSurveyQuerySpecialSurveyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goodsId", r.GoodsId)
	pop.SetParam(m, "orderSn", r.OrderSn)
	return m
}
