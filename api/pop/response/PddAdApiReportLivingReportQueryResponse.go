package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddAdApiReportLivingReportQueryResponse struct {
	pop.PopBaseResponse
	Response *PddAdApiReportLivingReportQueryResponseResponse `json:"response,omitempty"`
}

type PddAdApiReportLivingReportQueryResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddAdApiReportLivingReportQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddAdApiReportLivingReportQueryResponseResponseResult struct {
	DailyReportList []PddAdApiReportLivingReportQueryResponseResponseResultDailyReportListItem `json:"dailyReportList,omitempty"`
}

type PddAdApiReportLivingReportQueryResponseResponseResultDailyReportListItem struct {
	AvgPayAmount *float64 `json:"avgPayAmount,omitempty"`
	Cpm *float64 `json:"cpm,omitempty"`
	Date *string `json:"date,omitempty"`
	Gmv *int64 `json:"gmv,omitempty"`
	GoodsFavNum *int64 `json:"goodsFavNum,omitempty"`
	Gpm *float64 `json:"gpm,omitempty"`
	Impression *int64 `json:"impression,omitempty"`
	LiveCommentNum *int64 `json:"liveCommentNum,omitempty"`
	LiveCostPerOrder *float64 `json:"liveCostPerOrder,omitempty"`
	LiveFavRate *float64 `json:"liveFavRate,omitempty"`
	LiveLongRetention *int64 `json:"liveLongRetention,omitempty"`
	LivePaySpend *int64 `json:"livePaySpend,omitempty"`
	Opm *float64 `json:"opm,omitempty"`
	OrderNum *int64 `json:"orderNum,omitempty"`
	Roi *float64 `json:"roi,omitempty"`
	Spend *int64 `json:"spend,omitempty"`
	TotalFav *int64 `json:"totalFav,omitempty"`
}
