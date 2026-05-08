package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddAdApiReportStarMallReportQueryResponse struct {
	pop.PopBaseResponse
	Response *PddAdApiReportStarMallReportQueryResponseResponse `json:"response,omitempty"`
}

type PddAdApiReportStarMallReportQueryResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddAdApiReportStarMallReportQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddAdApiReportStarMallReportQueryResponseResponseResult struct {
	DailyReportList []PddAdApiReportStarMallReportQueryResponseResponseResultDailyReportListItem `json:"dailyReportList,omitempty"`
	PromotionBrandReport *PddAdApiReportStarMallReportQueryResponseResponseResultPromotionBrandReport `json:"promotionBrandReport,omitempty"`
}

type PddAdApiReportStarMallReportQueryResponseResponseResultDailyReportListItem struct {
	AvgPayAmount *float64 `json:"avgPayAmount,omitempty"`
	Click *int64 `json:"click,omitempty"`
	Cpm *float64 `json:"cpm,omitempty"`
	Ctr *float64 `json:"ctr,omitempty"`
	Cvr *float64 `json:"cvr,omitempty"`
	Date *string `json:"date,omitempty"`
	Gmv *int64 `json:"gmv,omitempty"`
	GoodsFavNum *int64 `json:"goodsFavNum,omitempty"`
	Impression *int64 `json:"impression,omitempty"`
	MallFavNum *int64 `json:"mallFavNum,omitempty"`
	OrderNum *int64 `json:"orderNum,omitempty"`
	Roi *float64 `json:"roi,omitempty"`
	Spend *int64 `json:"spend,omitempty"`
	TransactionCost *float64 `json:"transactionCost,omitempty"`
}

type PddAdApiReportStarMallReportQueryResponseResponseResultPromotionBrandReport struct {
	PromotionBrandReportItemList []PddAdApiReportStarMallReportQueryResponseResponseResultPromotionBrandReportPromotionBrandReportItemListItem `json:"promotionBrandReportItemList,omitempty"`
	Total *int64 `json:"total,omitempty"`
}

type PddAdApiReportStarMallReportQueryResponseResponseResultPromotionBrandReportPromotionBrandReportItemListItem struct {
	AdId *int64 `json:"adId,omitempty"`
	AdName *string `json:"adName,omitempty"`
	AvgPayAmount *float64 `json:"avgPayAmount,omitempty"`
	BrandName *string `json:"brandName,omitempty"`
	Click *int64 `json:"click,omitempty"`
	Cpm *float64 `json:"cpm,omitempty"`
	Ctr *float64 `json:"ctr,omitempty"`
	Cvr *float64 `json:"cvr,omitempty"`
	Gmv *int64 `json:"gmv,omitempty"`
	GoodsFavNum *int64 `json:"goodsFavNum,omitempty"`
	Impression *int64 `json:"impression,omitempty"`
	MallFavNum *int64 `json:"mallFavNum,omitempty"`
	OrderNum *int64 `json:"orderNum,omitempty"`
	Roi *float64 `json:"roi,omitempty"`
	Spend *int64 `json:"spend,omitempty"`
	TransactionCost *float64 `json:"transactionCost,omitempty"`
}
