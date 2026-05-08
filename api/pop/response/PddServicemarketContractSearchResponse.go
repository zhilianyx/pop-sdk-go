package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServicemarketContractSearchResponse struct {
	pop.PopBaseResponse
	ServicemarketContractSearchResponse *PddServicemarketContractSearchResponseServicemarketContractSearchResponse `json:"servicemarket_contract_search_response,omitempty"`
}

type PddServicemarketContractSearchResponseServicemarketContractSearchResponse struct {
	EndAt *int64 `json:"endAt,omitempty"`
	OrderSns []*string `json:"orderSns,omitempty"`
	SpecValue *PddServicemarketContractSearchResponseServicemarketContractSearchResponseSpecValue `json:"specValue,omitempty"`
	StartAt *int64 `json:"startAt,omitempty"`
}

type PddServicemarketContractSearchResponseServicemarketContractSearchResponseSpecValue struct {
	SpecValueList []PddServicemarketContractSearchResponseServicemarketContractSearchResponseSpecValueSpecValueListItem `json:"specValueList,omitempty"`
}

type PddServicemarketContractSearchResponseServicemarketContractSearchResponseSpecValueSpecValueListItem struct {
	Id *int64 `json:"id,omitempty"`
	SpecName *string `json:"specName,omitempty"`
	SpecValue *string `json:"specValue,omitempty"`
	TimeLengthValue *int64 `json:"timeLengthValue,omitempty"`
}
