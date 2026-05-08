package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallInfoGroupQueryPostResponse struct {
	pop.PopBaseResponse
	Response *PddMallInfoGroupQueryPostResponseResponse `json:"response,omitempty"`
}

type PddMallInfoGroupQueryPostResponseResponse struct {
	MallStoreGroupList []PddMallInfoGroupQueryPostResponseResponseMallStoreGroupListItem `json:"mall_store_group_list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddMallInfoGroupQueryPostResponseResponseMallStoreGroupListItem struct {
	GroupId *int `json:"group_id,omitempty"`
	GroupName *string `json:"group_name,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
}
