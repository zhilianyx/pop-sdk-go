package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddExpressChangeDepotInfoRequest struct {
	pop.BaseRequest
	DepotId *int64 `json:"depot_id,omitempty"`
	DepotCode *string `json:"depot_code,omitempty"`
	DepotName *string `json:"depot_name,omitempty"`
	DepotAlias *string `json:"depot_alias,omitempty"`
	DepotProvinceId *int `json:"depot_province_id,omitempty"`
	DepotCityId *int `json:"depot_city_id,omitempty"`
	DepotDistrictId *int `json:"depot_district_id,omitempty"`
	DepotAddress *string `json:"depot_address,omitempty"`
	ContactName *string `json:"contact_name,omitempty"`
	Telephone *string `json:"telephone,omitempty"`
	DepotRegion *string `json:"depot_region,omitempty"`
}

func (r *PddExpressChangeDepotInfoRequest) GetType() string { return "pdd.express.change.depot.info" }

func (r *PddExpressChangeDepotInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "depot_id", r.DepotId)
	pop.SetParam(m, "depot_code", r.DepotCode)
	pop.SetParam(m, "depot_name", r.DepotName)
	pop.SetParam(m, "depot_alias", r.DepotAlias)
	pop.SetParam(m, "depot_province_id", r.DepotProvinceId)
	pop.SetParam(m, "depot_city_id", r.DepotCityId)
	pop.SetParam(m, "depot_district_id", r.DepotDistrictId)
	pop.SetParam(m, "depot_address", r.DepotAddress)
	pop.SetParam(m, "contact_name", r.ContactName)
	pop.SetParam(m, "telephone", r.Telephone)
	pop.SetParam(m, "depot_region", r.DepotRegion)
	return m
}
