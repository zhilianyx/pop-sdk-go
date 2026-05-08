package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsLatestCommitStatusGetRequest struct {
	pop.BaseRequest
	GoodsIdList []*int64 `json:"goods_id_list,omitempty"`
}

func (r *PddGoodsLatestCommitStatusGetRequest) GetType() string { return "pdd.goods.latest.commit.status.get" }

func (r *PddGoodsLatestCommitStatusGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id_list", r.GoodsIdList)
	return m
}
