package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryCourierQueryResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryCourierQueryResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryCourierQueryResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryCourierQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryCourierQueryResponseResponseResult struct {
	DeliveryShipBranchList []PddLogisticsOnlinedeliveryCourierQueryResponseResponseResultDeliveryShipBranchListItem `json:"deliveryShipBranchList,omitempty"`
}

type PddLogisticsOnlinedeliveryCourierQueryResponseResponseResultDeliveryShipBranchListItem struct {
	ShipCode *string `json:"shipCode,omitempty"`
	ShipName *string `json:"shipName,omitempty"`
}
