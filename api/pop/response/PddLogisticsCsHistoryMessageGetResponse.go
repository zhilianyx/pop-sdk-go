package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsCsHistoryMessageGetResponse struct {
	pop.PopBaseResponse
	LogisticsCsHistoryMessageGetResponse *PddLogisticsCsHistoryMessageGetResponseLogisticsCsHistoryMessageGetResponse `json:"logistics_cs_history_message_get_response,omitempty"`
}

type PddLogisticsCsHistoryMessageGetResponseLogisticsCsHistoryMessageGetResponse struct {
	MessageInfos []PddLogisticsCsHistoryMessageGetResponseLogisticsCsHistoryMessageGetResponseMessageInfosItem `json:"message_infos,omitempty"`
}

type PddLogisticsCsHistoryMessageGetResponseLogisticsCsHistoryMessageGetResponseMessageInfosItem struct {
	Id *int64 `json:"id,omitempty"`
	MsgTs *string `json:"msg_ts,omitempty"`
	FromType *int `json:"from_type,omitempty"`
	Text *string `json:"text,omitempty"`
}
