package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPopMallBindRelationReportResponse struct {
	pop.PopBaseResponse
	Response *PddPopMallBindRelationReportResponseResponse `json:"response,omitempty"`
}

type PddPopMallBindRelationReportResponseResponse struct {
	Success *bool `json:"success,omitempty"`
}
