package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierCreateGroupChatRequest struct {
	pop.BaseRequest
	GroupCreateReq *PddKnockSupplierCreateGroupChatRequestGroupCreateReq `json:"group_create_req,omitempty"`
}

func (r *PddKnockSupplierCreateGroupChatRequest) GetType() string { return "pdd.knock.supplier.create.group.chat" }

func (r *PddKnockSupplierCreateGroupChatRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "group_create_req", r.GroupCreateReq)
	return m
}

type PddKnockSupplierCreateGroupChatRequestGroupCreateReq struct {
	GroupNotice *string `json:"group_notice,omitempty"`
	GroupTitle *string `json:"group_title,omitempty"`
	MemberUserNumberList []*string `json:"member_user_number_list,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
	OwnerUserNumber *string `json:"owner_user_number,omitempty"`
	UniqueId *string `json:"unique_id,omitempty"`
}
