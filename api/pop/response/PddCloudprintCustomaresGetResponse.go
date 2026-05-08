package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudprintCustomaresGetResponse struct {
	pop.PopBaseResponse
	PddCloudprintCustomaresGetResponse *PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponse `json:"pdd_cloudprint_customares_get_response,omitempty"`
}

type PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponse struct {
	Result *PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponseResult `json:"result,omitempty"`
}

type PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponseResult struct {
	Datas []PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponseResultDatasItem `json:"datas,omitempty"`
}

type PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponseResultDatasItem struct {
	CustomAreaId *int64 `json:"custom_area_id,omitempty"`
	CustomAreaName *string `json:"custom_area_name,omitempty"`
	CustomAreaUrl *string `json:"custom_area_url,omitempty"`
	Keys []PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponseResultDatasItemKeysItem `json:"keys,omitempty"`
}

type PddCloudprintCustomaresGetResponseInnerPddCloudprintCustomaresGetResponseResultDatasItemKeysItem struct {
}
