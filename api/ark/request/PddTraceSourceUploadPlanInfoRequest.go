package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTraceSourceUploadPlanInfoRequest struct {
	pop.BaseRequest
	ArriveTime *string `json:"arrive_time,omitempty"`
	BillNo *string `json:"bill_no,omitempty"`
	CiqDate *string `json:"ciq_date,omitempty"`
	CiqNo *string `json:"ciq_no,omitempty"`
	DealerOrg *string `json:"dealer_org,omitempty"`
	DeclareOrg *string `json:"declare_org,omitempty"`
	DespPortName *string `json:"desp_port_name,omitempty"`
	EntryDate *string `json:"entry_date,omitempty"`
	EntryNo *string `json:"entry_no,omitempty"`
	Goods []PddTraceSourceUploadPlanInfoRequestGoodsItem `json:"goods,omitempty"`
	ListDate *string `json:"list_date,omitempty"`
	ListNo *string `json:"list_no,omitempty"`
	LoadPort *string `json:"load_port,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
	PlanActiveTime *string `json:"plan_active_time,omitempty"`
	PlanCreatedTime *string `json:"plan_created_time,omitempty"`
	PlanNo *string `json:"plan_no,omitempty"`
	Port *string `json:"port,omitempty"`
	TransportMode *string `json:"transport_mode,omitempty"`
	WarehouseName *string `json:"warehouse_name,omitempty"`
}

func (r *PddTraceSourceUploadPlanInfoRequest) GetType() string { return "pdd.trace.source.upload.plan.info" }

func (r *PddTraceSourceUploadPlanInfoRequest) GetPlatform() int { return 1 }

func (r *PddTraceSourceUploadPlanInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "arrive_time", r.ArriveTime)
	pop.SetParam(m, "bill_no", r.BillNo)
	pop.SetParam(m, "ciq_date", r.CiqDate)
	pop.SetParam(m, "ciq_no", r.CiqNo)
	pop.SetParam(m, "dealer_org", r.DealerOrg)
	pop.SetParam(m, "declare_org", r.DeclareOrg)
	pop.SetParam(m, "desp_port_name", r.DespPortName)
	pop.SetParam(m, "entry_date", r.EntryDate)
	pop.SetParam(m, "entry_no", r.EntryNo)
	pop.SetParam(m, "goods", r.Goods)
	pop.SetParam(m, "list_date", r.ListDate)
	pop.SetParam(m, "list_no", r.ListNo)
	pop.SetParam(m, "load_port", r.LoadPort)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "mall_name", r.MallName)
	pop.SetParam(m, "plan_active_time", r.PlanActiveTime)
	pop.SetParam(m, "plan_created_time", r.PlanCreatedTime)
	pop.SetParam(m, "plan_no", r.PlanNo)
	pop.SetParam(m, "port", r.Port)
	pop.SetParam(m, "transport_mode", r.TransportMode)
	pop.SetParam(m, "warehouse_name", r.WarehouseName)
	return m
}

type PddTraceSourceUploadPlanInfoRequestGoodsItem struct {
	CodeAmount *int64 `json:"code_amount,omitempty"`
	EndSerialNo *string `json:"end_serial_no,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsImageUrl *string `json:"goods_image_url,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsOrigin *string `json:"goods_origin,omitempty"`
	GoodsProperty *string `json:"goods_property,omitempty"`
	GoodsSkuNo *string `json:"goods_sku_no,omitempty"`
	HsCode *string `json:"hs_code,omitempty"`
	HsName *string `json:"hs_name,omitempty"`
	StartSerialNo *string `json:"start_serial_no,omitempty"`
}
