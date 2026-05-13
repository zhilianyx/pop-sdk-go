package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderMergeShipOrderGroupResponse struct {
	pop.PopBaseResponse
	MergeShipOrderGroupResponse *PddOrderMergeShipOrderGroupResponseMergeShipOrderGroupResponse `json:"merge_ship_order_group_response,omitempty"`
}

type PddOrderMergeShipOrderGroupResponseMergeShipOrderGroupResponse struct {
	OrderGroupList []PddOrderMergeShipOrderGroupResponseMergeShipOrderGroupResponseOrderGroupListItem `json:"order_group_list,omitempty"`
}

type PddOrderMergeShipOrderGroupResponseMergeShipOrderGroupResponseOrderGroupListItem struct {
	OrderSnList []*string `json:"order_sn_list,omitempty"`
}
