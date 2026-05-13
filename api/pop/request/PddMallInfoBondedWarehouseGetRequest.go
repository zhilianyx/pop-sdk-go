package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoBondedWarehouseGetRequest struct {
	pop.BaseRequest
}

func (r *PddMallInfoBondedWarehouseGetRequest) GetType() string { return "pdd.mall.info.bonded.warehouse.get" }

func (r *PddMallInfoBondedWarehouseGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
