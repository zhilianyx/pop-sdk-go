package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdyPdpUserAddResponse struct {
	pop.PopBaseResponse
	DdyPdpUserAddResponse *PddDdyPdpUserAddResponseDdyPdpUserAddResponse `json:"ddy_pdp_user_add_response,omitempty"`
}

type PddDdyPdpUserAddResponseDdyPdpUserAddResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
