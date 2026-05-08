package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierQueryMemberInfoByUserNumberResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSupplierQueryMemberInfoByUserNumberResponseResultValue struct {
	Dismissed *bool `json:"dismissed,omitempty"`
	EncryptedUuid *string `json:"encrypted_uuid,omitempty"`
	Jobs []PddKnockSupplierQueryMemberInfoByUserNumberResponseResultValueJobsItem `json:"jobs,omitempty"`
	KnockId *string `json:"knock_id,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	UserNumber *string `json:"user_number,omitempty"`
}

type PddKnockSupplierQueryMemberInfoByUserNumberResponseResultValueJobsItem struct {
	EncryptedJobId *string `json:"encrypted_job_id,omitempty"`
	EncryptedSupplierOrg *PddKnockSupplierQueryMemberInfoByUserNumberResponseResultValueJobsItemEncryptedSupplierOrg `json:"encrypted_supplier_org,omitempty"`
	JobNickName *string `json:"job_nick_name,omitempty"`
	UserNumber *string `json:"user_number,omitempty"`
}

type PddKnockSupplierQueryMemberInfoByUserNumberResponseResultValueJobsItemEncryptedSupplierOrg struct {
	EncryptedOrgNo *string `json:"encrypted_org_no,omitempty"`
	OrgName *string `json:"org_name,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
}
