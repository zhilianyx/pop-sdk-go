package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCommitStatusGetRequest struct {
	pop.BaseRequest
	GoodsCommitIdList []*int64 `json:"goods_commit_id_list,omitempty"`
}

func (r *PddGoodsCommitStatusGetRequest) GetType() string { return "pdd.goods.commit.status.get" }

func (r *PddGoodsCommitStatusGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_commit_id_list", r.GoodsCommitIdList)
	return m
}
