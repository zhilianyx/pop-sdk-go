package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallInfoGroupAddStorePostRequest struct {
	pop.BaseRequest
	GroupId *int64 `json:"group_id,omitempty"`
	StoreIdList []*int64 `json:"store_id_list,omitempty"`
}

func (r *PddMallInfoGroupAddStorePostRequest) GetType() string { return "pdd.mall.info.group.add.store.post" }

func (r *PddMallInfoGroupAddStorePostRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "group_id", r.GroupId)
	pop.SetParam(m, "store_id_list", r.StoreIdList)
	return m
}
