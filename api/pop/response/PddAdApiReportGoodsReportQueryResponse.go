package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddAdApiReportGoodsReportQueryResponse struct {
	pop.PopBaseResponse
	Response *PddAdApiReportGoodsReportQueryResponseResponse `json:"response,omitempty"`
}

type PddAdApiReportGoodsReportQueryResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddAdApiReportGoodsReportQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddAdApiReportGoodsReportQueryResponseResponseResult struct {
	DailyReportList []PddAdApiReportGoodsReportQueryResponseResponseResultDailyReportListItem `json:"dailyReportList,omitempty"`
	GoodsReportList []PddAdApiReportGoodsReportQueryResponseResponseResultGoodsReportListItem `json:"goodsReportList,omitempty"`
}

type PddAdApiReportGoodsReportQueryResponseResponseResultDailyReportListItem struct {
	AvgPayAmount *float64 `json:"avgPayAmount,omitempty"`
	Click *int64 `json:"click,omitempty"`
	Ctr *float64 `json:"ctr,omitempty"`
	Cvr *float64 `json:"cvr,omitempty"`
	Date *string `json:"date,omitempty"`
	GlobalTakeRate *float64 `json:"globalTakeRate,omitempty"`
	Gmv *int64 `json:"gmv,omitempty"`
	Impression *int64 `json:"impression,omitempty"`
	NetGmv *int64 `json:"netGmv,omitempty"`
	NetGmvRate *float64 `json:"netGmvRate,omitempty"`
	NetOrderNum *int64 `json:"netOrderNum,omitempty"`
	OrderNum *int64 `json:"orderNum,omitempty"`
	OrderSpend *int64 `json:"orderSpend,omitempty"`
	OrderSpendNetCostPerOrder *float64 `json:"orderSpendNetCostPerOrder,omitempty"`
	OrderSpendNetRoi *float64 `json:"orderSpendNetRoi,omitempty"`
	Roi *float64 `json:"roi,omitempty"`
	Spend *int64 `json:"spend,omitempty"`
	TransactionCost *float64 `json:"transactionCost,omitempty"`
}

type PddAdApiReportGoodsReportQueryResponseResponseResultGoodsReportListItem struct {
	AvgDirectPayAmount *float64 `json:"avgDirectPayAmount,omitempty"`
	AvgIndirectPayAmount *float64 `json:"avgIndirectPayAmount,omitempty"`
	AvgPayAmount *float64 `json:"avgPayAmount,omitempty"`
	BillingImpression *int64 `json:"billingImpression,omitempty"`
	Click *int64 `json:"click,omitempty"`
	Cpc *float64 `json:"cpc,omitempty"`
	Ctr *float64 `json:"ctr,omitempty"`
	Cvr *float64 `json:"cvr,omitempty"`
	DirectGmv *int64 `json:"directGmv,omitempty"`
	DirectOrderNum *int64 `json:"directOrderNum,omitempty"`
	GlobalTakeRate *float64 `json:"globalTakeRate,omitempty"`
	Gmv *int64 `json:"gmv,omitempty"`
	GoodsFavSpend *int64 `json:"goodsFavSpend,omitempty"`
	GoodsId *int64 `json:"goodsId,omitempty"`
	Impression *int64 `json:"impression,omitempty"`
	IndirectGmv *int64 `json:"indirectGmv,omitempty"`
	IndirectOrderNum *int64 `json:"indirectOrderNum,omitempty"`
	InquirySpend *int64 `json:"inquirySpend,omitempty"`
	MallFavSpend *int64 `json:"mallFavSpend,omitempty"`
	MultiGoalCostPerGoodsFav *float64 `json:"multiGoalCostPerGoodsFav,omitempty"`
	MultiGoalCostPerInquiry *float64 `json:"multiGoalCostPerInquiry,omitempty"`
	MultiGoalCostPerMallFav *float64 `json:"multiGoalCostPerMallFav,omitempty"`
	MultiGoalGoodsFavNum *int64 `json:"multiGoalGoodsFavNum,omitempty"`
	MultiGoalInquiryNum *int64 `json:"multiGoalInquiryNum,omitempty"`
	MultiGoalMallFavNum *int64 `json:"multiGoalMallFavNum,omitempty"`
	NetGmv *int64 `json:"netGmv,omitempty"`
	NetGmvRate *float64 `json:"netGmvRate,omitempty"`
	NetOrderNum *int64 `json:"netOrderNum,omitempty"`
	OrderNum *int64 `json:"orderNum,omitempty"`
	OrderSpend *int64 `json:"orderSpend,omitempty"`
	OrderSpendNetCostPerOrder *float64 `json:"orderSpendNetCostPerOrder,omitempty"`
	OrderSpendNetRoi *float64 `json:"orderSpendNetRoi,omitempty"`
	Roi *float64 `json:"roi,omitempty"`
	Spend *int64 `json:"spend,omitempty"`
	TransactionCost *float64 `json:"transactionCost,omitempty"`
}
