package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoStoreGetRequest struct {
	pop.BaseRequest
	City *string `json:"city,omitempty"`
	District *string `json:"district,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	Province *string `json:"province,omitempty"`
	StoreId *int64 `json:"store_id,omitempty"`
	StoreName *string `json:"store_name,omitempty"`
	StoreNumber *string `json:"store_number,omitempty"`
}

func (r *PddMallInfoStoreGetRequest) GetType() string { return "pdd.mall.info.store.get" }

func (r *PddMallInfoStoreGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "city", r.City)
	pop.SetParam(m, "district", r.District)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "province", r.Province)
	pop.SetParam(m, "store_id", r.StoreId)
	pop.SetParam(m, "store_name", r.StoreName)
	pop.SetParam(m, "store_number", r.StoreNumber)
	return m
}
