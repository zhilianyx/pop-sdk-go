package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudprintStdtemplatesGetResponse struct {
	pop.PopBaseResponse
	PddCloudprintStdtemplatesGetResponse *PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponse `json:"pdd_cloudprint_stdtemplates_get_response,omitempty"`
}

type PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponse struct {
	Result *PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponseResult `json:"result,omitempty"`
}

type PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponseResult struct {
	Datas []PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponseResultDatasItem `json:"datas,omitempty"`
}

type PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponseResultDatasItem struct {
	StandardTemplates []PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponseResultDatasItemStandardTemplatesItem `json:"standard_templates,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

type PddCloudprintStdtemplatesGetResponseInnerPddCloudprintStdtemplatesGetResponseResultDatasItemStandardTemplatesItem struct {
	StandardTemplateId *int64 `json:"standard_template_id,omitempty"`
	StandardTemplateName *string `json:"standard_template_name,omitempty"`
	StandardTemplateUrl *string `json:"standard_template_url,omitempty"`
	StandardWaybillType *int `json:"standard_waybill_type,omitempty"`
}
