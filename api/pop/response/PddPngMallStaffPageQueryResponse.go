package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPngMallStaffPageQueryResponse struct {
	pop.PopBaseResponse
	MallStaffPageQueryResponse *PddPngMallStaffPageQueryResponseMallStaffPageQueryResponse `json:"mall_staff_page_query_response,omitempty"`
}

type PddPngMallStaffPageQueryResponseMallStaffPageQueryResponse struct {
	Data []PddPngMallStaffPageQueryResponseMallStaffPageQueryResponseDataItem `json:"data,omitempty"`
	HasMore *bool `json:"has_more,omitempty"`
	LastId *int64 `json:"last_id,omitempty"`
}

type PddPngMallStaffPageQueryResponseMallStaffPageQueryResponseDataItem struct {
	Phone *string `json:"phone,omitempty"`
	StaffId *int64 `json:"staff_id,omitempty"`
}
