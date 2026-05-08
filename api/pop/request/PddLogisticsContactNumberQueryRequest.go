package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsContactNumberQueryRequest struct {
	pop.BaseRequest
	OperationDesc *string `json:"operation_desc,omitempty"`
	OperationType *string `json:"operation_type,omitempty"`
	QueryStationCity *string `json:"query_station_city,omitempty"`
	QueryStationCode *string `json:"query_station_code,omitempty"`
	QueryStationName *string `json:"query_station_name,omitempty"`
	QueryStationProvince *string `json:"query_station_province,omitempty"`
	SendStationCity *string `json:"send_station_city,omitempty"`
	SendStationCode *string `json:"send_station_code,omitempty"`
	SendStationName *string `json:"send_station_name,omitempty"`
	SendStationProvince *string `json:"send_station_province,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
	UserId *string `json:"user_id,omitempty"`
	UserName *string `json:"user_name,omitempty"`
}

func (r *PddLogisticsContactNumberQueryRequest) GetType() string { return "pdd.logistics.contact.number.query" }

func (r *PddLogisticsContactNumberQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "operation_desc", r.OperationDesc)
	pop.SetParam(m, "operation_type", r.OperationType)
	pop.SetParam(m, "query_station_city", r.QueryStationCity)
	pop.SetParam(m, "query_station_code", r.QueryStationCode)
	pop.SetParam(m, "query_station_name", r.QueryStationName)
	pop.SetParam(m, "query_station_province", r.QueryStationProvince)
	pop.SetParam(m, "send_station_city", r.SendStationCity)
	pop.SetParam(m, "send_station_code", r.SendStationCode)
	pop.SetParam(m, "send_station_name", r.SendStationName)
	pop.SetParam(m, "send_station_province", r.SendStationProvince)
	pop.SetParam(m, "tracking_number", r.TrackingNumber)
	pop.SetParam(m, "user_id", r.UserId)
	pop.SetParam(m, "user_name", r.UserName)
	return m
}
