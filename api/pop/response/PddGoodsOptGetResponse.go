package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsOptGetResponse struct {
	pop.PopBaseResponse
	GoodsOptGetResponse *PddGoodsOptGetResponseGoodsOptGetResponse `json:"goods_opt_get_response,omitempty"`
}

type PddGoodsOptGetResponseGoodsOptGetResponse struct {
	GoodsOptList []PddGoodsOptGetResponseGoodsOptGetResponseGoodsOptListItem `json:"goods_opt_list,omitempty"`
}

type PddGoodsOptGetResponseGoodsOptGetResponseGoodsOptListItem struct {
	Level *int `json:"level,omitempty"`
	OptId *int64 `json:"opt_id,omitempty"`
	OptName *string `json:"opt_name,omitempty"`
	ParentOptId *int64 `json:"parent_opt_id,omitempty"`
}
