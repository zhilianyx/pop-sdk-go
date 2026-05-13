package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoGroupListStoreGetResponse struct {
	pop.PopBaseResponse
	MallInfoGroupListStoreGetResponse *PddMallInfoGroupListStoreGetResponseMallInfoGroupListStoreGetResponse `json:"mall_info_group_list_store_get_response,omitempty"`
}

type PddMallInfoGroupListStoreGetResponseMallInfoGroupListStoreGetResponse struct {
	MallStoreFinalVoList []PddMallInfoGroupListStoreGetResponseMallInfoGroupListStoreGetResponseMallStoreFinalVoListItem `json:"mall_store_final_vo_list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddMallInfoGroupListStoreGetResponseMallInfoGroupListStoreGetResponseMallStoreFinalVoListItem struct {
	BusinessStatus *int `json:"businessStatus,omitempty"`
	City *string `json:"city,omitempty"`
	District *string `json:"district,omitempty"`
	Exists *bool `json:"exists,omitempty"`
	Province *string `json:"province,omitempty"`
	StoreAddress *string `json:"storeAddress,omitempty"`
	StoreId *int64 `json:"storeId,omitempty"`
	StoreName *string `json:"storeName,omitempty"`
	StoreNumber *string `json:"storeNumber,omitempty"`
}
