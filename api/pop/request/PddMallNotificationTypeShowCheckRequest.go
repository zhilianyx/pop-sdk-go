package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallNotificationTypeShowCheckRequest struct {
	pop.BaseRequest
	NotificationType *string `json:"notification_type,omitempty"`
}

func (r *PddMallNotificationTypeShowCheckRequest) GetType() string { return "pdd.mall.notification.type.show.check" }

func (r *PddMallNotificationTypeShowCheckRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "notification_type", r.NotificationType)
	return m
}
