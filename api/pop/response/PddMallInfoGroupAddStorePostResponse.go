package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallInfoGroupAddStorePostResponse struct {
	pop.PopBaseResponse
	MallInfoGroupAddStorePostResponse *PddMallInfoGroupAddStorePostResponseMallInfoGroupAddStorePostResponse `json:"mall_info_group_add_store_post_response,omitempty"`
}

type PddMallInfoGroupAddStorePostResponseMallInfoGroupAddStorePostResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
