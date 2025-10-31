package models

type APIItemsResponse struct {
	Items            []APIItem `json:"Items"`
	TotalRecordCount int       `json:"TotalRecordCount"`
	StartIndex       int       `json:"StartIndex"`
}
