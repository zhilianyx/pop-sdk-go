package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderUploadDeliveryFeatureResponse struct {
	pop.PopBaseResponse
	UploadDeliveryFeatureResponse *PddOrderUploadDeliveryFeatureResponseUploadDeliveryFeatureResponse `json:"upload_delivery_feature_response,omitempty"`
}

type PddOrderUploadDeliveryFeatureResponseUploadDeliveryFeatureResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
