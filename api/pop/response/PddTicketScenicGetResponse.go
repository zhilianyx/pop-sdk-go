package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketScenicGetResponse struct {
	pop.PopBaseResponse
	Response *PddTicketScenicGetResponseResponse `json:"response,omitempty"`
}

type PddTicketScenicGetResponseResponse struct {
	AreaList []PddTicketScenicGetResponseResponseAreaListItem `json:"area_list,omitempty"`
}

type PddTicketScenicGetResponseResponseAreaListItem struct {
	Latitude *float64 `json:"latitude,omitempty"`
	LocationType *int `json:"location_type,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	ScenicId *int64 `json:"scenic_id,omitempty"`
	ScenicName *string `json:"scenic_name,omitempty"`
}
