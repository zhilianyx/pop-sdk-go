package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCustomsSendGoodsRecordRequest struct {
	pop.BaseRequest
	Request *PddCustomsSendGoodsRecordRequestRequest `json:"request,omitempty"`
}

func (r *PddCustomsSendGoodsRecordRequest) GetType() string { return "pdd.customs.send.goods.record" }

func (r *PddCustomsSendGoodsRecordRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddCustomsSendGoodsRecordRequestRequest struct {
	GoodsList []PddCustomsSendGoodsRecordRequestRequestGoodsListItem `json:"goods_list,omitempty"`
}

type PddCustomsSendGoodsRecordRequestRequestGoodsListItem struct {
	BarCode *string `json:"bar_code,omitempty"`
	BondedWarehouseName *string `json:"bonded_warehouse_name,omitempty"`
	BrandChineseName *string `json:"brand_chinese_name,omitempty"`
	BrandEnglishName *string `json:"brand_english_name,omitempty"`
	Category *string `json:"category,omitempty"`
	ConsumptionTaxRate *float64 `json:"consumption_tax_rate,omitempty"`
	CostPrice *float64 `json:"cost_price,omitempty"`
	CustomsCode *string `json:"customs_code,omitempty"`
	EbcName *string `json:"ebc_name,omitempty"`
	EmsNo *string `json:"ems_no,omitempty"`
	ExpirationDate *string `json:"expiration_date,omitempty"`
	GrossWeight *float64 `json:"gross_weight,omitempty"`
	HsCode *string `json:"hs_code,omitempty"`
	ImgUrl *string `json:"img_url,omitempty"`
	ItemNo *string `json:"item_no,omitempty"`
	ItemRecordNo *string `json:"item_record_no,omitempty"`
	ManufacturingCompanyName *string `json:"manufacturing_company_name,omitempty"`
	ManufacturingCompanyRegistrationNo *string `json:"manufacturing_company_registration_no,omitempty"`
	ManufacturingFactoryAddress *string `json:"manufacturing_factory_address,omitempty"`
	NetWeight *float64 `json:"net_weight,omitempty"`
	PortCode *string `json:"port_code,omitempty"`
	ProducingCountry *string `json:"producing_country,omitempty"`
	ProductRecordNo *string `json:"product_record_no,omitempty"`
	Qty1 *float64 `json:"qty1,omitempty"`
	Qty2 *float64 `json:"qty2,omitempty"`
	RecordChineseName *string `json:"record_chinese_name,omitempty"`
	RecordEnglishName *string `json:"record_english_name,omitempty"`
	RecordModel *string `json:"record_model,omitempty"`
	Specification *string `json:"specification,omitempty"`
	Stock *int64 `json:"stock,omitempty"`
	StockTime *string `json:"stock_time,omitempty"`
	TariffRate *float64 `json:"tariff_rate,omitempty"`
	Unit *string `json:"unit,omitempty"`
	Unit1 *string `json:"unit1,omitempty"`
	Unit2 *string `json:"unit2,omitempty"`
	UnitPrice *float64 `json:"unit_price,omitempty"`
	ValueAddedTaxRate *float64 `json:"value_added_tax_rate,omitempty"`
	VendorName *string `json:"vendor_name,omitempty"`
	WcCode *string `json:"wc_code,omitempty"`
	WcName *string `json:"wc_name,omitempty"`
	Website *string `json:"website,omitempty"`
	WrapType *string `json:"wrap_type,omitempty"`
}
