package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRefundImagesGetRequest struct {
	pop.BaseRequest
	Request *PddRefundImagesGetRequestRequest `json:"request,omitempty"`
}

func (r *PddRefundImagesGetRequest) GetType() string { return "pdd.refund.images.get" }

func (r *PddRefundImagesGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddRefundImagesGetRequestRequest struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
