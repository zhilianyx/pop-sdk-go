package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDeleteGoodsCommitRequest struct {
	pop.BaseRequest
	GoodsIds []*int64 `json:"goods_ids,omitempty"`
}

func (r *PddDeleteGoodsCommitRequest) GetType() string { return "pdd.delete.goods.commit" }

func (r *PddDeleteGoodsCommitRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_ids", r.GoodsIds)
	return m
}
