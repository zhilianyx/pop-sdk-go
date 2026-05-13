package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderUpdateAddressRequest struct {
	pop.BaseRequest
	Address *string `json:"address,omitempty"`
	City *string `json:"city,omitempty"`
	CityId *int `json:"city_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Province *string `json:"province,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	ReceiverName *string `json:"receiver_name,omitempty"`
	ReceiverPhone *string `json:"receiver_phone,omitempty"`
	Street *string `json:"street,omitempty"`
	StreetId *int64 `json:"street_id,omitempty"`
	Town *string `json:"town,omitempty"`
	TownId *int `json:"town_id,omitempty"`
}

func (r *PddOrderUpdateAddressRequest) GetType() string { return "pdd.order.update.address" }

func (r *PddOrderUpdateAddressRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "address", r.Address)
	pop.SetParam(m, "city", r.City)
	pop.SetParam(m, "city_id", r.CityId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "province", r.Province)
	pop.SetParam(m, "province_id", r.ProvinceId)
	pop.SetParam(m, "receiver_name", r.ReceiverName)
	pop.SetParam(m, "receiver_phone", r.ReceiverPhone)
	pop.SetParam(m, "street", r.Street)
	pop.SetParam(m, "street_id", r.StreetId)
	pop.SetParam(m, "town", r.Town)
	pop.SetParam(m, "town_id", r.TownId)
	return m
}
