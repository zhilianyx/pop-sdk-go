package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkWeappQrcodeUrlGenResponse struct {
	pop.PopBaseResponse
	WeappQrcodeGenerateResponse *PddDdkWeappQrcodeUrlGenResponseWeappQrcodeGenerateResponse `json:"weapp_qrcode_generate_response,omitempty"`
}

type PddDdkWeappQrcodeUrlGenResponseWeappQrcodeGenerateResponse struct {
	Url *string `json:"url,omitempty"`
}
