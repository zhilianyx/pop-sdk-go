package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoGroupRemoveStoreGetRequest struct {
	pop.BaseRequest
	GroupId *int64 `json:"group_id,omitempty"`
	StoreIdList []*int64 `json:"store_id_list,omitempty"`
}

func (r *PddMallInfoGroupRemoveStoreGetRequest) GetType() string { return "pdd.mall.info.group.remove.store.get" }

func (r *PddMallInfoGroupRemoveStoreGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "group_id", r.GroupId)
	pop.SetParam(m, "store_id_list", r.StoreIdList)
	return m
}
