package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainQueryLoginStateResponse struct {
	pop.PopBaseResponse
	Response *PddTrainQueryLoginStateResponseResponse `json:"response,omitempty"`
}

type PddTrainQueryLoginStateResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddTrainQueryLoginStateResponseResponseResult `json:"result,omitempty"`
}

type PddTrainQueryLoginStateResponseResponseResult struct {
	AppDeviceNo *string `json:"app_device_no,omitempty"`
	AppVersionNo *string `json:"app_version_no,omitempty"`
	Bbid *string `json:"bbid,omitempty"`
	CookieStr *string `json:"cookie_str,omitempty"`
	DfpStr *string `json:"dfp_str,omitempty"`
}
