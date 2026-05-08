package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallInfoStoreGetResponse struct {
	pop.PopBaseResponse
	Res *PddMallInfoStoreGetResponseRes `json:"res,omitempty"`
}

type PddMallInfoStoreGetResponseRes struct {
	MallStoreVOList []PddMallInfoStoreGetResponseResMallStoreVOListItem `json:"mallStoreVOList,omitempty"`
}

type PddMallInfoStoreGetResponseResMallStoreVOListItem struct {
	AuditStatus *int `json:"audit_status,omitempty"`
	City *string `json:"city,omitempty"`
	District *string `json:"district,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	PoiLatitude *float64 `json:"poi_latitude,omitempty"`
	PoiLongitude *float64 `json:"poi_longitude,omitempty"`
	Province *string `json:"province,omitempty"`
	StoreAddress *string `json:"store_address,omitempty"`
	StoreId *int64 `json:"store_id,omitempty"`
	StoreName *string `json:"store_name,omitempty"`
	StoreNumber *string `json:"store_number,omitempty"`
}
