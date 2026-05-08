package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudSecurityEventTrackingBatchOrderRequest struct {
	pop.BaseRequest
	EventType *int `json:"eventType,omitempty"`
	OrderEvents []PddCloudSecurityEventTrackingBatchOrderRequestOrderEventsItem `json:"orderEvents,omitempty"`
}

func (r *PddCloudSecurityEventTrackingBatchOrderRequest) GetType() string { return "pdd.cloud.security.event.tracking.batch.order" }

func (r *PddCloudSecurityEventTrackingBatchOrderRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "eventType", r.EventType)
	pop.SetParam(m, "orderEvents", r.OrderEvents)
	return m
}

type PddCloudSecurityEventTrackingBatchOrderRequestOrderEventsItem struct {
	MallIdList []*int64 `json:"mallIdList,omitempty"`
	Operation *string `json:"operation,omitempty"`
	OrderList []*string `json:"orderList,omitempty"`
	Pati *string `json:"pati,omitempty"`
	SendTo *string `json:"sendTo,omitempty"`
	Timestamp *int64 `json:"timestamp,omitempty"`
	Url *string `json:"url,omitempty"`
	UserId *string `json:"userId,omitempty"`
	UserIp *string `json:"userIp,omitempty"`
	SensitiveFieldEnumList []*int `json:"sensitiveFieldEnumList,omitempty"`
	IsEncrypt *bool `json:"isEncrypt,omitempty"`
}
