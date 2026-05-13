package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierQueryMemberInfoByMobileMd5Response struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSupplierQueryMemberInfoByMobileMd5ResponseResultValue struct {
	Dismissed *bool `json:"dismissed,omitempty"`
	EncryptedUuid *string `json:"encrypted_uuid,omitempty"`
	Jobs []PddKnockSupplierQueryMemberInfoByMobileMd5ResponseResultValueJobsItem `json:"jobs,omitempty"`
	KnockId *string `json:"knock_id,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
}

type PddKnockSupplierQueryMemberInfoByMobileMd5ResponseResultValueJobsItem struct {
	EncryptedJobId *string `json:"encrypted_job_id,omitempty"`
	EncryptedSupplierOrg *PddKnockSupplierQueryMemberInfoByMobileMd5ResponseResultValueJobsItemEncryptedSupplierOrg `json:"encrypted_supplier_org,omitempty"`
	JobNickName *string `json:"job_nick_name,omitempty"`
}

type PddKnockSupplierQueryMemberInfoByMobileMd5ResponseResultValueJobsItemEncryptedSupplierOrg struct {
	EncryptedOrgNo *string `json:"encrypted_org_no,omitempty"`
	OrgName *string `json:"org_name,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
}
