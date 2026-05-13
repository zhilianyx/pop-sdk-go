package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoBondedWarehouseGetResponse struct {
	pop.PopBaseResponse
	MallInfoBondedWarehouseGetResponse *PddMallInfoBondedWarehouseGetResponseMallInfoBondedWarehouseGetResponse `json:"mall_info_bonded_warehouse_get_response,omitempty"`
}

type PddMallInfoBondedWarehouseGetResponseMallInfoBondedWarehouseGetResponse struct {
	InfoList []PddMallInfoBondedWarehouseGetResponseMallInfoBondedWarehouseGetResponseInfoListItem `json:"info_list,omitempty"`
}

type PddMallInfoBondedWarehouseGetResponseMallInfoBondedWarehouseGetResponseInfoListItem struct {
	BondedWarehouseKey *string `json:"bonded_warehouse_key,omitempty"`
	BondedWarehouseName *string `json:"bonded_warehouse_name,omitempty"`
	CustomsClearanceServiceProviderList []*string `json:"customs_clearance_service_provider_list,omitempty"`
	CustomsDeclarationLocation *string `json:"customs_declaration_location,omitempty"`
}
