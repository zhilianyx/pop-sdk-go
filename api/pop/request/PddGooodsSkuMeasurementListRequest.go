package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGooodsSkuMeasurementListRequest struct {
	pop.BaseRequest
}

func (r *PddGooodsSkuMeasurementListRequest) GetType() string { return "pdd.gooods.sku.measurement.list" }

func (r *PddGooodsSkuMeasurementListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
