package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWaybillSearchResponse struct {
	pop.PopBaseResponse
	PddWaybillSearchResponse *PddWaybillSearchResponseInnerPddWaybillSearchResponse `json:"pdd_waybill_search_response,omitempty"`
}

type PddWaybillSearchResponseInnerPddWaybillSearchResponse struct {
	WaybillApplySubscriptionCols []PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItem `json:"waybill_apply_subscription_cols,omitempty"`
}

type PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItem struct {
	BranchAccountCols []PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItem `json:"branch_account_cols,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
	WpType *int `json:"wp_type,omitempty"`
}

type PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItem struct {
	AllocatedQuantity *int64 `json:"allocated_quantity,omitempty"`
	BranchCode *string `json:"branch_code,omitempty"`
	BranchName *string `json:"branch_name,omitempty"`
	CancelQuantity *int64 `json:"cancel_quantity,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	RecycledQuantity *int64 `json:"recycled_quantity,omitempty"`
	ServiceInfoCols []PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemServiceInfoColsItem `json:"service_info_cols,omitempty"`
	ShippAddressCols []PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemShippAddressColsItem `json:"shipp_address_cols,omitempty"`
	VasAccountCols []PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemVasAccountColsItem `json:"vas_account_cols,omitempty"`
}

type PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemServiceInfoColsItem struct {
	Required *bool `json:"required,omitempty"`
	ServiceAttributes []PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemServiceInfoColsItemServiceAttributesItem `json:"service_attributes,omitempty"`
	ServiceCode *string `json:"service_code,omitempty"`
	ServiceDesc *string `json:"service_desc,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
}

type PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemServiceInfoColsItemServiceAttributesItem struct {
	AttributeCode *string `json:"attribute_code,omitempty"`
	AttributeName *string `json:"attribute_name,omitempty"`
	AttributeType *string `json:"attribute_type,omitempty"`
	TypeDesc *string `json:"type_desc,omitempty"`
}

type PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemShippAddressColsItem struct {
	City *string `json:"city,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Country *string `json:"country,omitempty"`
}

type PddWaybillSearchResponseInnerPddWaybillSearchResponseWaybillApplySubscriptionColsItemBranchAccountColsItemVasAccountColsItem struct {
	AccountTypeDesc *string `json:"account_type_desc,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	AllocatedQuantity *int64 `json:"allocated_quantity,omitempty"`
	CancelQuantity *int64 `json:"cancel_quantity,omitempty"`
	RecycledQuantity *int64 `json:"recycled_quantity,omitempty"`
}
