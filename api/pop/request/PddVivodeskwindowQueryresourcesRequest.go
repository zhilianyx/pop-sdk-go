package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVivodeskwindowQueryresourcesRequest struct {
	pop.BaseRequest
	Request *PddVivodeskwindowQueryresourcesRequestRequest `json:"request,omitempty"`
}

func (r *PddVivodeskwindowQueryresourcesRequest) GetType() string { return "pdd.vivodeskwindow.queryresources" }

func (r *PddVivodeskwindowQueryresourcesRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddVivodeskwindowQueryresourcesRequestRequest struct {
	AppVersion *string `json:"appVersion,omitempty"`
	Count *int `json:"count,omitempty"`
	Ip *string `json:"ip,omitempty"`
	Lang *string `json:"lang,omitempty"`
	Model *string `json:"model,omitempty"`
	Oaid *string `json:"oaid,omitempty"`
	OsVersion *string `json:"osVersion,omitempty"`
	SceneTag []*string `json:"sceneTag,omitempty"`
	Ua *string `json:"ua,omitempty"`
}
