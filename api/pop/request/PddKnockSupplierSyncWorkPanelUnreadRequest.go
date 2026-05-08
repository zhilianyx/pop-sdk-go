package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierSyncWorkPanelUnreadRequest struct {
	pop.BaseRequest
	SyncWorkPanelReq *PddKnockSupplierSyncWorkPanelUnreadRequestSyncWorkPanelReq `json:"sync_work_panel_req,omitempty"`
}

func (r *PddKnockSupplierSyncWorkPanelUnreadRequest) GetType() string { return "pdd.knock.supplier.sync.work.panel.unread" }

func (r *PddKnockSupplierSyncWorkPanelUnreadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "sync_work_panel_req", r.SyncWorkPanelReq)
	return m
}

type PddKnockSupplierSyncWorkPanelUnreadRequestSyncWorkPanelReq struct {
	KnockId *string `json:"knock_id,omitempty"`
	UnreadNum *int `json:"unread_num,omitempty"`
}
