package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsMaterialQueryResponse struct {
	pop.PopBaseResponse
	MaterialList []PddGoodsMaterialQueryResponseMaterialListItem `json:"material_list,omitempty"`
}

type PddGoodsMaterialQueryResponseMaterialListItem struct {
	AppealCheckComment *string `json:"appeal_check_comment,omitempty"`
	CheckComment *string `json:"check_comment,omitempty"`
	CheckStatus *int `json:"check_status,omitempty"`
	Content *string `json:"content,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MaterialId *int64 `json:"material_id,omitempty"`
	OnlineMaterial *string `json:"online_material,omitempty"`
	Type *int `json:"type,omitempty"`
}
