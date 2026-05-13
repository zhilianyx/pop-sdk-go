package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSyncSupplierOrgInfoRequest struct {
	pop.BaseRequest
	SyncRequest *PddKnockSyncSupplierOrgInfoRequestSyncRequest `json:"sync_request,omitempty"`
}

func (r *PddKnockSyncSupplierOrgInfoRequest) GetType() string { return "pdd.knock.sync.supplier.org.info" }

func (r *PddKnockSyncSupplierOrgInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "sync_request", r.SyncRequest)
	return m
}

type PddKnockSyncSupplierOrgInfoRequestSyncRequest struct {
	SupplierOrgSyncInfos []PddKnockSyncSupplierOrgInfoRequestSyncRequestSupplierOrgSyncInfosItem `json:"supplier_org_sync_infos,omitempty"`
}

type PddKnockSyncSupplierOrgInfoRequestSyncRequestSupplierOrgSyncInfosItem struct {
	OrgName *string `json:"org_name,omitempty"`
	OrgNumber *string `json:"org_number,omitempty"`
	OrgShortName *string `json:"org_short_name,omitempty"`
	SupplierOrgSyncAction *string `json:"supplier_org_sync_action,omitempty"`
}
