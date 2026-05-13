package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVirtualGameServerQueryResponse struct {
	pop.PopBaseResponse
	GameServerQueryResponse *PddVirtualGameServerQueryResponseGameServerQueryResponse `json:"game_server_query_response,omitempty"`
}

type PddVirtualGameServerQueryResponseGameServerQueryResponse struct {
	GoodsConfigCode *string `json:"goods_config_code,omitempty"`
	GoodsConfigId *int64 `json:"goods_config_id,omitempty"`
	GoodsConfigName *string `json:"goods_config_name,omitempty"`
	ItemList []PddVirtualGameServerQueryResponseGameServerQueryResponseItemListItem `json:"item_list,omitempty"`
}

type PddVirtualGameServerQueryResponseGameServerQueryResponseItemListItem struct {
	Children []PddVirtualGameServerQueryResponseGameServerQueryResponseItemListItemChildrenItem `json:"children,omitempty"`
	Id *int64 `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	Type *int `json:"type,omitempty"`
}

type PddVirtualGameServerQueryResponseGameServerQueryResponseItemListItemChildrenItem struct {
	Id *int64 `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	Type *int `json:"type,omitempty"`
}
