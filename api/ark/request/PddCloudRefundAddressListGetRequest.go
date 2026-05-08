package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudRefundAddressListGetRequest struct {
	pop.BaseRequest
	MallId *int64 `json:"mall_id,omitempty"`
}

func (r *PddCloudRefundAddressListGetRequest) GetType() string { return "pdd.cloud.refund.address.list.get" }

func (r *PddCloudRefundAddressListGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudRefundAddressListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "mall_id", r.MallId)
	return m
}
