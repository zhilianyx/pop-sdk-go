package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFdsRoleGetResponse struct {
	pop.PopBaseResponse
	PddFdsRoleGetResponse *PddFdsRoleGetResponseInnerPddFdsRoleGetResponse `json:"pdd_fds_role_get_response,omitempty"`
}

type PddFdsRoleGetResponseInnerPddFdsRoleGetResponse struct {
	MallRole *int `json:"mall_role,omitempty"`
}
