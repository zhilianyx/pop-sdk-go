package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseSupplierStorageUpdateResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseSupplierStorageUpdateResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseSupplierStorageUpdateResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddKttPurchaseSupplierStorageUpdateResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseSupplierStorageUpdateResponseResponseResult struct {
	IsAllSuccess *bool `json:"isAllSuccess,omitempty"`
}
