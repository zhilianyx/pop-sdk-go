package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthMemberAuthorityQueryResponse struct {
	pop.PopBaseResponse
	AuthorityQueryResponse *PddDdkOauthMemberAuthorityQueryResponseAuthorityQueryResponse `json:"authority_query_response,omitempty"`
}

type PddDdkOauthMemberAuthorityQueryResponseAuthorityQueryResponse struct {
	Bind *int `json:"bind,omitempty"`
}
