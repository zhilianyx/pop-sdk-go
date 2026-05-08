package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudWebsessionSendRequest struct {
	pop.BaseRequest
	CacheType *string `json:"cache_type,omitempty"`
	SessionInfoList []PddCloudWebsessionSendRequestSessionInfoListItem `json:"session_info_list,omitempty"`
}

func (r *PddCloudWebsessionSendRequest) GetType() string { return "pdd.cloud.websession.send" }

func (r *PddCloudWebsessionSendRequest) GetPlatform() int { return 1 }

func (r *PddCloudWebsessionSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cache_type", r.CacheType)
	pop.SetParam(m, "session_info_list", r.SessionInfoList)
	return m
}

type PddCloudWebsessionSendRequestSessionInfoListItem struct {
	Key *string `json:"key,omitempty"`
	Value *string `json:"value,omitempty"`
	ExpirTime *int64 `json:"expir_time,omitempty"`
	Function *string `json:"function,omitempty"`
}
