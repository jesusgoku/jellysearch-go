package models

type APISearchHintsResponse struct {
	SearchHints      []APIItem `json:"SearchHints"`
	TotalRecordCount int       `json:"TotalRecordCount"`
}
