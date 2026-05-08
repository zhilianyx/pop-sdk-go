package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRdcPddgeniusSendgoodsCancelResponse struct {
	pop.PopBaseResponse
	RdcPddgeniusSendgoodsCancelResponse *PddRdcPddgeniusSendgoodsCancelResponseRdcPddgeniusSendgoodsCancelResponse `json:"rdc_pddgenius_sendgoods_cancel_response,omitempty"`
}

type PddRdcPddgeniusSendgoodsCancelResponseRdcPddgeniusSendgoodsCancelResponse struct {
	Result *PddRdcPddgeniusSendgoodsCancelResponseRdcPddgeniusSendgoodsCancelResponseResult `json:"result,omitempty"`
}

type PddRdcPddgeniusSendgoodsCancelResponseRdcPddgeniusSendgoodsCancelResponseResult struct {
	ResultData *PddRdcPddgeniusSendgoodsCancelResponseRdcPddgeniusSendgoodsCancelResponseResultResultData `json:"result_data,omitempty"`
}

type PddRdcPddgeniusSendgoodsCancelResponseRdcPddgeniusSendgoodsCancelResponseResultResultData struct {
	RefundId *int64 `json:"refund_id,omitempty"`
}
