package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSyncSupplierMemberInfoResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSyncSupplierMemberInfoResponseResultValue struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockSyncSupplierMemberInfoResponseResultValueResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSyncSupplierMemberInfoResponseResultValueResult struct {
	Dismissed *bool `json:"dismissed,omitempty"`
	EncryptedUuid *string `json:"encrypted_uuid,omitempty"`
	Jobs []PddKnockSyncSupplierMemberInfoResponseResultValueResultJobsItem `json:"jobs,omitempty"`
	KnockId *string `json:"knock_id,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
}

type PddKnockSyncSupplierMemberInfoResponseResultValueResultJobsItem struct {
	EncryptedJobId *string `json:"encrypted_job_id,omitempty"`
	EncryptedSupplierOrg *PddKnockSyncSupplierMemberInfoResponseResultValueResultJobsItemEncryptedSupplierOrg `json:"encrypted_supplier_org,omitempty"`
}

type PddKnockSyncSupplierMemberInfoResponseResultValueResultJobsItemEncryptedSupplierOrg struct {
	EncryptedOrgNo *string `json:"encrypted_org_no,omitempty"`
	OrgName *string `json:"org_name,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
}
