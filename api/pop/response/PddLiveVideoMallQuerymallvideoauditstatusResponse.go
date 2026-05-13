package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLiveVideoMallQuerymallvideoauditstatusResponse struct {
	pop.PopBaseResponse
	Response *PddLiveVideoMallQuerymallvideoauditstatusResponseResponse `json:"response,omitempty"`
}

type PddLiveVideoMallQuerymallvideoauditstatusResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddLiveVideoMallQuerymallvideoauditstatusResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLiveVideoMallQuerymallvideoauditstatusResponseResponseResult struct {
	AuditStatus *int `json:"auditStatus,omitempty"`
}
