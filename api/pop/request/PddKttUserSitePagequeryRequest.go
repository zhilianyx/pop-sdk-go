package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttUserSitePagequeryRequest struct {
	pop.BaseRequest
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddKttUserSitePagequeryRequest) GetType() string { return "pdd.ktt.user.site.pagequery" }

func (r *PddKttUserSitePagequeryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page_no", r.PageNo)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
