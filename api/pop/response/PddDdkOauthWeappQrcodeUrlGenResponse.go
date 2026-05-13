package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthWeappQrcodeUrlGenResponse struct {
	pop.PopBaseResponse
	WeappQrcodeGenerateResponse *PddDdkOauthWeappQrcodeUrlGenResponseWeappQrcodeGenerateResponse `json:"weapp_qrcode_generate_response,omitempty"`
}

type PddDdkOauthWeappQrcodeUrlGenResponseWeappQrcodeGenerateResponse struct {
	Url *string `json:"url,omitempty"`
}
