package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddStockWareUpdateRequest struct {
	pop.BaseRequest
	Id *int64 `json:"id,omitempty"`
	WareType *int `json:"ware_type,omitempty"`
	WareInfos []PddStockWareUpdateRequestWareInfosItem `json:"ware_infos,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	Note *string `json:"note,omitempty"`
	ServiceQuality *int `json:"service_quality,omitempty"`
	Volume *int `json:"volume,omitempty"`
	Length *int `json:"length,omitempty"`
	Width *int `json:"width,omitempty"`
	Height *int `json:"height,omitempty"`
	Weight *int `json:"weight,omitempty"`
	GrossWeight *int `json:"gross_weight,omitempty"`
	NetWeight *int `json:"net_weight,omitempty"`
	TareWeight *int `json:"tare_weight,omitempty"`
	Price *int `json:"price,omitempty"`
	Color *string `json:"color,omitempty"`
	Packing *string `json:"packing,omitempty"`
}

func (r *PddStockWareUpdateRequest) GetType() string { return "pdd.stock.ware.update" }

func (r *PddStockWareUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "id", r.Id)
	pop.SetParam(m, "ware_type", r.WareType)
	pop.SetParam(m, "ware_infos", r.WareInfos)
	pop.SetParam(m, "ware_sn", r.WareSn)
	pop.SetParam(m, "ware_name", r.WareName)
	pop.SetParam(m, "note", r.Note)
	pop.SetParam(m, "service_quality", r.ServiceQuality)
	pop.SetParam(m, "volume", r.Volume)
	pop.SetParam(m, "length", r.Length)
	pop.SetParam(m, "width", r.Width)
	pop.SetParam(m, "height", r.Height)
	pop.SetParam(m, "weight", r.Weight)
	pop.SetParam(m, "gross_weight", r.GrossWeight)
	pop.SetParam(m, "net_weight", r.NetWeight)
	pop.SetParam(m, "tare_weight", r.TareWeight)
	pop.SetParam(m, "price", r.Price)
	pop.SetParam(m, "color", r.Color)
	pop.SetParam(m, "packing", r.Packing)
	return m
}

type PddStockWareUpdateRequestWareInfosItem struct {
	WareId *int64 `json:"ware_id,omitempty"`
	WareQuantity *int `json:"ware_quantity,omitempty"`
}
