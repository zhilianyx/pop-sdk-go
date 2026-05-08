package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddAdApiReportBannerReportQueryResponse struct {
	pop.PopBaseResponse
	Response *PddAdApiReportBannerReportQueryResponseResponse `json:"response,omitempty"`
}

type PddAdApiReportBannerReportQueryResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddAdApiReportBannerReportQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddAdApiReportBannerReportQueryResponseResponseResult struct {
	DailyReportList []PddAdApiReportBannerReportQueryResponseResponseResultDailyReportListItem `json:"dailyReportList,omitempty"`
}

type PddAdApiReportBannerReportQueryResponseResponseResultDailyReportListItem struct {
	Date *string `json:"date,omitempty"`
	Spend *int64 `json:"spend,omitempty"`
}
