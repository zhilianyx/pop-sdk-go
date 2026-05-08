package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsMaterialCreateRequest struct {
	pop.BaseRequest
	Content *string `json:"content,omitempty"`
	FileId *int64 `json:"file_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MaterialType *int `json:"material_type,omitempty"`
}

func (r *PddGoodsMaterialCreateRequest) GetType() string { return "pdd.goods.material.create" }

func (r *PddGoodsMaterialCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "content", r.Content)
	pop.SetParam(m, "file_id", r.FileId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "material_type", r.MaterialType)
	return m
}
