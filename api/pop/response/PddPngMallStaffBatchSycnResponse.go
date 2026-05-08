package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPngMallStaffBatchSycnResponse struct {
	pop.PopBaseResponse
	MallStaffBatchSyncResponse *PddPngMallStaffBatchSycnResponseMallStaffBatchSyncResponse `json:"mall_staff_batch_sync_response,omitempty"`
}

type PddPngMallStaffBatchSycnResponseMallStaffBatchSyncResponse struct {
	PushResult []PddPngMallStaffBatchSycnResponseMallStaffBatchSyncResponsePushResultItem `json:"push_result,omitempty"`
}

type PddPngMallStaffBatchSycnResponseMallStaffBatchSyncResponsePushResultItem struct {
	PushStatus *int `json:"push_status,omitempty"`
	StaffId *int64 `json:"staff_id,omitempty"`
}
