package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkStatisticsDataQueryResponse struct {
	pop.PopBaseResponse
	StatisticsDataResponse *PddDdkStatisticsDataQueryResponseStatisticsDataResponse `json:"statistics_data_response,omitempty"`
}

type PddDdkStatisticsDataQueryResponseStatisticsDataResponse struct {
	DataList []PddDdkStatisticsDataQueryResponseStatisticsDataResponseDataListItem `json:"data_list,omitempty"`
}

type PddDdkStatisticsDataQueryResponseStatisticsDataResponseDataListItem struct {
	CustomParameters *string `json:"custom_parameters,omitempty"`
	EndTime *string `json:"end_time,omitempty"`
	OrderAmount *int64 `json:"order_amount,omitempty"`
	OrderNum *int64 `json:"order_num,omitempty"`
	PId *string `json:"p_id,omitempty"`
	StartTime *string `json:"start_time,omitempty"`
}
