package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCommitDetailGetRequest struct {
	pop.BaseRequest
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddGoodsCommitDetailGetRequest) GetType() string { return "pdd.goods.commit.detail.get" }

func (r *PddGoodsCommitDetailGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_commit_id", r.GoodsCommitId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
