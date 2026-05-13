package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkUrlShortParseRequest struct {
	pop.BaseRequest
	OriginalUrl *string `json:"original_url,omitempty"`
}

func (r *PddDdkUrlShortParseRequest) GetType() string { return "pdd.ddk.url.short.parse" }

func (r *PddDdkUrlShortParseRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "original_url", r.OriginalUrl)
	return m
}
