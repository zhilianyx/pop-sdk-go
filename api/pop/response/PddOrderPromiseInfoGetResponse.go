package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderPromiseInfoGetResponse struct {
	pop.PopBaseResponse
	PromiseInfoGetResponse *PddOrderPromiseInfoGetResponsePromiseInfoGetResponse `json:"promise_info_get_response,omitempty"`
}

type PddOrderPromiseInfoGetResponsePromiseInfoGetResponse struct {
	PromiseInfo *PddOrderPromiseInfoGetResponsePromiseInfoGetResponsePromiseInfo `json:"promise_info,omitempty"`
}

type PddOrderPromiseInfoGetResponsePromiseInfoGetResponsePromiseInfo struct {
	IsDeleted *bool `json:"is_deleted,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PromiseDesc *string `json:"promise_desc,omitempty"`
	PromiseLevel *int `json:"promise_level,omitempty"`
	PromiseStatus *int `json:"promise_status,omitempty"`
	PromiseType *int `json:"promise_type,omitempty"`
	PromiseId *int64 `json:"promise_id,omitempty"`
	SceneType *int `json:"scene_type,omitempty"`
	UpdatedAt *string `json:"updated_at,omitempty"`
}
