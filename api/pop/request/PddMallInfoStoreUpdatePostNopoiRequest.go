package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoStoreUpdatePostNopoiRequest struct {
	pop.BaseRequest
	BusinessStatus *int `json:"business_status,omitempty"`
	BusinessWeekList []*int `json:"business_week_list,omitempty"`
	City *string `json:"city,omitempty"`
	District *string `json:"district,omitempty"`
	EndBusinessHour *string `json:"end_business_hour,omitempty"`
	PoiLatitude *float64 `json:"poi_latitude,omitempty"`
	PoiLongitude *float64 `json:"poi_longitude,omitempty"`
	Province *string `json:"province,omitempty"`
	StartBusinessHour *string `json:"start_business_hour,omitempty"`
	StoreAddress *string `json:"store_address,omitempty"`
	StoreId *int64 `json:"store_id,omitempty"`
	StoreName *string `json:"store_name,omitempty"`
	StoreNumber *string `json:"store_number,omitempty"`
	StorePhone *string `json:"store_phone,omitempty"`
	TradeType *int `json:"trade_type,omitempty"`
}

func (r *PddMallInfoStoreUpdatePostNopoiRequest) GetType() string { return "pdd.mall.info.store.update.post.nopoi" }

func (r *PddMallInfoStoreUpdatePostNopoiRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "business_status", r.BusinessStatus)
	pop.SetParam(m, "business_week_list", r.BusinessWeekList)
	pop.SetParam(m, "city", r.City)
	pop.SetParam(m, "district", r.District)
	pop.SetParam(m, "end_business_hour", r.EndBusinessHour)
	pop.SetParam(m, "poi_latitude", r.PoiLatitude)
	pop.SetParam(m, "poi_longitude", r.PoiLongitude)
	pop.SetParam(m, "province", r.Province)
	pop.SetParam(m, "start_business_hour", r.StartBusinessHour)
	pop.SetParam(m, "store_address", r.StoreAddress)
	pop.SetParam(m, "store_id", r.StoreId)
	pop.SetParam(m, "store_name", r.StoreName)
	pop.SetParam(m, "store_number", r.StoreNumber)
	pop.SetParam(m, "store_phone", r.StorePhone)
	pop.SetParam(m, "trade_type", r.TradeType)
	return m
}
