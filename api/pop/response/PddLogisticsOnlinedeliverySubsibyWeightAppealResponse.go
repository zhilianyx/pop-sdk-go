package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliverySubsibyWeightAppealResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliverySubsibyWeightAppealResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliverySubsibyWeightAppealResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliverySubsibyWeightAppealResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliverySubsibyWeightAppealResponseResponseResult struct {
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *bool `json:"result,omitempty"`
}
