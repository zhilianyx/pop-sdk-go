package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOrdertraceGetResponse struct {
	pop.PopBaseResponse
	LogisticsOrdertraceGetResposne *PddLogisticsOrdertraceGetResponseLogisticsOrdertraceGetResposne `json:"logistics_ordertrace_get_resposne,omitempty"`
}

type PddLogisticsOrdertraceGetResponseLogisticsOrdertraceGetResposne struct {
	TraceList []PddLogisticsOrdertraceGetResponseLogisticsOrdertraceGetResposneTraceListItem `json:"trace_list,omitempty"`
}

type PddLogisticsOrdertraceGetResponseLogisticsOrdertraceGetResposneTraceListItem struct {
	Action *string `json:"action,omitempty"`
	Desc *string `json:"desc,omitempty"`
	NodeDescription *string `json:"node_description,omitempty"`
	StatusDesc *string `json:"status_desc,omitempty"`
	StatusTime *string `json:"status_time,omitempty"`
	Time *string `json:"time,omitempty"`
}
