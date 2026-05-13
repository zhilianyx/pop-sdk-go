package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWmsWaybillFetchRequest struct {
	pop.BaseRequest
	Request *PddWmsWaybillFetchRequestRequest `json:"request,omitempty"`
}

func (r *PddWmsWaybillFetchRequest) GetType() string { return "pdd.wms.waybill.fetch" }

func (r *PddWmsWaybillFetchRequest) GetPlatform() int { return 1 }

func (r *PddWmsWaybillFetchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddWmsWaybillFetchRequestRequest struct {
	Order *PddWmsWaybillFetchRequestRequestOrder `json:"order,omitempty"`
	WaybillAccount *PddWmsWaybillFetchRequestRequestWaybillAccount `json:"waybillAccount,omitempty"`
}

type PddWmsWaybillFetchRequestRequestOrder struct {
	OrderCode *string `json:"orderCode,omitempty"`
	OrderType *string `json:"orderType,omitempty"`
}

type PddWmsWaybillFetchRequestRequestWaybillAccount struct {
	AddressDetail *string `json:"addressDetail,omitempty"`
	CityName *string `json:"cityName,omitempty"`
	DistrictName *string `json:"districtName,omitempty"`
	ExpressCode *string `json:"expressCode,omitempty"`
	ProvinceName *string `json:"provinceName,omitempty"`
	TemplateUrl *string `json:"templateUrl,omitempty"`
	WaybillMallId *string `json:"waybillMallId,omitempty"`
}
