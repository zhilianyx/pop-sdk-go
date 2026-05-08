package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkMemberAuthorityQueryResponse struct {
	pop.PopBaseResponse
	AuthorityQueryResponse *PddDdkMemberAuthorityQueryResponseAuthorityQueryResponse `json:"authority_query_response,omitempty"`
}

type PddDdkMemberAuthorityQueryResponseAuthorityQueryResponse struct {
	Bind *int `json:"bind,omitempty"`
}
