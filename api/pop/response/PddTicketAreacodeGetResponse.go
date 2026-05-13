package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketAreacodeGetResponse struct {
	pop.PopBaseResponse
	Response *PddTicketAreacodeGetResponseResponse `json:"response,omitempty"`
}

type PddTicketAreacodeGetResponseResponse struct {
	AreaList []PddTicketAreacodeGetResponseResponseAreaListItem `json:"area_list,omitempty"`
}

type PddTicketAreacodeGetResponseResponseAreaListItem struct {
	Code *int `json:"code,omitempty"`
	Level *int `json:"level,omitempty"`
	Name *string `json:"name,omitempty"`
	ParentCode *int `json:"parent_code,omitempty"`
}
