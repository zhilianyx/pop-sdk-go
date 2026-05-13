package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDeleteDraftCommitRequest struct {
	pop.BaseRequest
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddDeleteDraftCommitRequest) GetType() string { return "pdd.delete.draft.commit" }

func (r *PddDeleteDraftCommitRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_commit_id", r.GoodsCommitId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
