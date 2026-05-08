package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddExpressDepotListGetResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *PddExpressDepotListGetResponseOpenApiResponse `json:"open_api_response,omitempty"`
}

type PddExpressDepotListGetResponseOpenApiResponse struct {
	Count *int `json:"count,omitempty"`
	DepotList []PddExpressDepotListGetResponseOpenApiResponseDepotListItem `json:"depot_list,omitempty"`
}

type PddExpressDepotListGetResponseOpenApiResponseDepotListItem struct {
	Address *string `json:"address,omitempty"`
	Alias *string `json:"alias,omitempty"`
	City *int `json:"city,omitempty"`
	Code *string `json:"code,omitempty"`
	ContactName *string `json:"contact_name,omitempty"`
	ContactTel *string `json:"contact_tel,omitempty"`
	DepotId *int64 `json:"depot_id,omitempty"`
	District *int `json:"district,omitempty"`
	IdStr *string `json:"id_str,omitempty"`
	Name *string `json:"name,omitempty"`
	Province *int `json:"province,omitempty"`
	Type *int `json:"type,omitempty"`
	Zip *string `json:"zip,omitempty"`
}
