package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderTradeinInfoResponse struct {
	pop.PopBaseResponse
	Response *PddOrderTradeinInfoResponseResponse `json:"response,omitempty"`
}

type PddOrderTradeinInfoResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddOrderTradeinInfoResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddOrderTradeinInfoResponseResponseResult struct {
}

type PddOrderTradeinInfoResponseResponseResultOrderActivityInfoMapValue struct {
	AttachmentUploadRuleList []PddOrderTradeinInfoResponseResponseResultOrderActivityInfoMapValueAttachmentUploadRuleListItem `json:"attachment_upload_rule_list,omitempty"`
	BrandName *string `json:"brand_name,omitempty"`
	CateCode *string `json:"cate_code,omitempty"`
	EnergyEfficiencyRate *string `json:"energy_efficiency_rate,omitempty"`
	IsOneStoreMultiRegionOrder *bool `json:"is_one_store_multi_region_order,omitempty"`
	NeedBindSnCode *bool `json:"need_bind_sn_code,omitempty"`
	NeedUploadSnCode *bool `json:"need_upload_sn_code,omitempty"`
	PayTransactionId *string `json:"pay_transaction_id,omitempty"`
	ReportAuditInfo *PddOrderTradeinInfoResponseResponseResultOrderActivityInfoMapValueReportAuditInfo `json:"report_audit_info,omitempty"`
	SponsorCityName *string `json:"sponsor_city_name,omitempty"`
	SponsorDistrictName *string `json:"sponsor_district_name,omitempty"`
	SponsorProvinceName *string `json:"sponsor_province_name,omitempty"`
	SubMallId *int64 `json:"sub_mall_id,omitempty"`
	SubMallName *string `json:"sub_mall_name,omitempty"`
	SubsidyEffective *bool `json:"subsidy_effective,omitempty"`
}

type PddOrderTradeinInfoResponseResponseResultOrderActivityInfoMapValueAttachmentUploadRuleListItem struct {
	AttachmentType *int `json:"attachment_type,omitempty"`
	MaxUploadNum *int `json:"max_upload_num,omitempty"`
	UploadStatus *int `json:"upload_status,omitempty"`
}

type PddOrderTradeinInfoResponseResponseResultOrderActivityInfoMapValueReportAuditInfo struct {
	AuditErrorReason *string `json:"audit_error_reason,omitempty"`
	AuditStatus *int `json:"audit_status,omitempty"`
	ReportErrorReason *string `json:"report_error_reason,omitempty"`
	ReportStatus *int `json:"report_status,omitempty"`
}
