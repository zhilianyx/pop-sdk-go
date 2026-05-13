package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallCpsProtocolStatusQueryResponse struct {
	pop.PopBaseResponse
	MallCpsProtocolStatusQueryResponse *PddMallCpsProtocolStatusQueryResponseMallCpsProtocolStatusQueryResponse `json:"mall_cps_protocol_status_query_response,omitempty"`
}

type PddMallCpsProtocolStatusQueryResponseMallCpsProtocolStatusQueryResponse struct {
	Status *bool `json:"status,omitempty"`
}
