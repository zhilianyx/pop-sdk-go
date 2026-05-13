package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoGroupRemoveStoreGetResponse struct {
	pop.PopBaseResponse
	MallInfoGroupRemoveStoreGetResponse *PddMallInfoGroupRemoveStoreGetResponseMallInfoGroupRemoveStoreGetResponse `json:"mall_info_group_remove_store_get_response,omitempty"`
}

type PddMallInfoGroupRemoveStoreGetResponseMallInfoGroupRemoveStoreGetResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
