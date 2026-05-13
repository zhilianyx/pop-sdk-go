package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPmcUserGetResponse struct {
	pop.PopBaseResponse
	PmcUserGetResponse *PddPmcUserGetResponsePmcUserGetResponse `json:"pmc_user_get_response,omitempty"`
}

type PddPmcUserGetResponsePmcUserGetResponse struct {
	PmcUser *PddPmcUserGetResponsePmcUserGetResponsePmcUser `json:"pmc_user,omitempty"`
}

type PddPmcUserGetResponsePmcUserGetResponsePmcUser struct {
	Created *string `json:"created,omitempty"`
	IsExpire *int `json:"is_expire,omitempty"`
	Modified *string `json:"modified,omitempty"`
	OwnerId *string `json:"owner_id,omitempty"`
	Topics []*string `json:"topics,omitempty"`
}
