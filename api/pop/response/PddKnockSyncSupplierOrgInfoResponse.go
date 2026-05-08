package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSyncSupplierOrgInfoResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSyncSupplierOrgInfoResponseResultValue struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockSyncSupplierOrgInfoResponseResultValueResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSyncSupplierOrgInfoResponseResultValueResult struct {
	EncryptedOrgNo *string `json:"encrypted_org_no,omitempty"`
	OrgName *string `json:"org_name,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
}
