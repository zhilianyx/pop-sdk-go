package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTraceSourceUploadCodeInfoRequest struct {
	pop.BaseRequest
	SerialNumList []PddTraceSourceUploadCodeInfoRequestSerialNumListItem `json:"serial_num_list,omitempty"`
}

func (r *PddTraceSourceUploadCodeInfoRequest) GetType() string { return "pdd.trace.source.upload.code.info" }

func (r *PddTraceSourceUploadCodeInfoRequest) GetPlatform() int { return 1 }

func (r *PddTraceSourceUploadCodeInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "serial_num_list", r.SerialNumList)
	return m
}

type PddTraceSourceUploadCodeInfoRequestSerialNumListItem struct {
	EncodedSerialNum *string `json:"encoded_serial_num,omitempty"`
	SerialNum *string `json:"serial_num,omitempty"`
}
