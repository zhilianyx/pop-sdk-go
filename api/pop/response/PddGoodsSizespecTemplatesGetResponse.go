package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSizespecTemplatesGetResponse struct {
	pop.PopBaseResponse
	Response *PddGoodsSizespecTemplatesGetResponseResponse `json:"response,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddGoodsSizespecTemplatesGetResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponseResult struct {
	Data []PddGoodsSizespecTemplatesGetResponseResponseResultDataItem `json:"data,omitempty"`
	Limit *int `json:"limit,omitempty"`
	Offset *int `json:"offset,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponseResultDataItem struct {
	ClassId *int64 `json:"class_id,omitempty"`
	Content *PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContent `json:"content,omitempty"`
	CreateAt *int64 `json:"create_at,omitempty"`
	ExtendType *int `json:"extend_type,omitempty"`
	Id *int64 `json:"id,omitempty"`
	IsDefault *bool `json:"is_default,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	Name *string `json:"name,omitempty"`
	Reusable *bool `json:"reusable,omitempty"`
	UpdateAt *int64 `json:"update_at,omitempty"`
	Used *int64 `json:"used,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContent struct {
	Meta *PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentMeta `json:"meta,omitempty"`
	PicUrl *string `json:"pic_url,omitempty"`
	Records []PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentRecordsItem `json:"records,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentMeta struct {
	BatchableElementIds []*int `json:"batchable_element_ids,omitempty"`
	Elements []PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentMetaElementsItem `json:"elements,omitempty"`
	Groups []PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentMetaGroupsItem `json:"groups,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentMetaElementsItem struct {
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentMetaGroupsItem struct {
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddGoodsSizespecTemplatesGetResponseResponseResultDataItemContentRecordsItem struct {
}
