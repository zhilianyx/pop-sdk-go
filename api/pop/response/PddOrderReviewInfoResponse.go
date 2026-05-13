package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderReviewInfoResponse struct {
	pop.PopBaseResponse
	Response *PddOrderReviewInfoResponseResponse `json:"response,omitempty"`
}

type PddOrderReviewInfoResponseResponse struct {
	OrderReviewInfoList []PddOrderReviewInfoResponseResponseOrderReviewInfoListItem `json:"order_review_info_list,omitempty"`
}

type PddOrderReviewInfoResponseResponseOrderReviewInfoListItem struct {
	EstimatedReviewTime *int `json:"estimated_review_time,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
