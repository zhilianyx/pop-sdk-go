package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCommitListGetRequest struct {
	pop.BaseRequest
	CheckStatus *int `json:"check_status,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddGoodsCommitListGetRequest) GetType() string { return "pdd.goods.commit.list.get" }

func (r *PddGoodsCommitListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "check_status", r.CheckStatus)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
