package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTicketGoodsQueryRequest struct {
	pop.BaseRequest
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddTicketGoodsQueryRequest) GetType() string { return "pdd.ticket.goods.query" }

func (r *PddTicketGoodsQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_commit_id", r.GoodsCommitId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
