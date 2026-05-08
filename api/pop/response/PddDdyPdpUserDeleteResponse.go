package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdyPdpUserDeleteResponse struct {
	pop.PopBaseResponse
	DdyPdpUsersDeleteResponse *PddDdyPdpUserDeleteResponseDdyPdpUsersDeleteResponse `json:"ddy_pdp_users_delete_response,omitempty"`
}

type PddDdyPdpUserDeleteResponseDdyPdpUsersDeleteResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
