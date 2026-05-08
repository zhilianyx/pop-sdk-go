package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddAdApiReportGoodsReportQueryRequest struct {
	pop.BaseRequest
	EndDateString *string `json:"endDateString,omitempty"`
	GoodsIdList []*int64 `json:"goodsIdList,omitempty"`
	PromotionScene *int `json:"promotionScene,omitempty"`
	StartDateString *string `json:"startDateString,omitempty"`
}

func (r *PddAdApiReportGoodsReportQueryRequest) GetType() string { return "pdd.ad.api.report.goods.report.query" }

func (r *PddAdApiReportGoodsReportQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "endDateString", r.EndDateString)
	pop.SetParam(m, "goodsIdList", r.GoodsIdList)
	pop.SetParam(m, "promotionScene", r.PromotionScene)
	pop.SetParam(m, "startDateString", r.StartDateString)
	return m
}
