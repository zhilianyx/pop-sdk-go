package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSyncSupplierMemberInfoRequest struct {
	pop.BaseRequest
	SyncRequest *PddKnockSyncSupplierMemberInfoRequestSyncRequest `json:"sync_request,omitempty"`
}

func (r *PddKnockSyncSupplierMemberInfoRequest) GetType() string { return "pdd.knock.sync.supplier.member.info" }

func (r *PddKnockSyncSupplierMemberInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "sync_request", r.SyncRequest)
	return m
}

type PddKnockSyncSupplierMemberInfoRequestSyncRequest struct {
	SupplierMemberSyncInfos []PddKnockSyncSupplierMemberInfoRequestSyncRequestSupplierMemberSyncInfosItem `json:"supplier_member_sync_infos,omitempty"`
}

type PddKnockSyncSupplierMemberInfoRequestSyncRequestSupplierMemberSyncInfosItem struct {
	Email *string `json:"email,omitempty"`
	EncryptedJobId *string `json:"encrypted_job_id,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
	SyncAction *string `json:"sync_action,omitempty"`
	TempUser *bool `json:"temp_user,omitempty"`
	UserNumber *string `json:"user_number,omitempty"`
}
