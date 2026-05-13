package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddExpressAddDepotRequest struct {
	pop.BaseRequest
	ContactName *string `json:"contact_name,omitempty"`
	DepotAddress *string `json:"depot_address,omitempty"`
	DepotAlias *string `json:"depot_alias,omitempty"`
	DepotCityId *int `json:"depot_city_id,omitempty"`
	DepotCode *string `json:"depot_code,omitempty"`
	DepotDistrictId *int `json:"depot_district_id,omitempty"`
	DepotName *string `json:"depot_name,omitempty"`
	DepotProvinceId *int `json:"depot_province_id,omitempty"`
	Telephone *string `json:"telephone,omitempty"`
	ZipCode *string `json:"zip_code,omitempty"`
}

func (r *PddExpressAddDepotRequest) GetType() string { return "pdd.express.add.depot" }

func (r *PddExpressAddDepotRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "contact_name", r.ContactName)
	pop.SetParam(m, "depot_address", r.DepotAddress)
	pop.SetParam(m, "depot_alias", r.DepotAlias)
	pop.SetParam(m, "depot_city_id", r.DepotCityId)
	pop.SetParam(m, "depot_code", r.DepotCode)
	pop.SetParam(m, "depot_district_id", r.DepotDistrictId)
	pop.SetParam(m, "depot_name", r.DepotName)
	pop.SetParam(m, "depot_province_id", r.DepotProvinceId)
	pop.SetParam(m, "telephone", r.Telephone)
	pop.SetParam(m, "zip_code", r.ZipCode)
	return m
}
