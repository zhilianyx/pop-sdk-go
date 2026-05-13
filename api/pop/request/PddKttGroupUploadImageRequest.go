package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGroupUploadImageRequest struct {
	pop.BaseRequest
	Url *string `json:"url,omitempty"`
}

func (r *PddKttGroupUploadImageRequest) GetType() string { return "pdd.ktt.group.upload.image" }

func (r *PddKttGroupUploadImageRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "url", r.Url)
	return m
}
