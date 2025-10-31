package constants

import "github.com/jesusgoku/jellysearch-go/models"

var EmptySearchHintsResponse models.APISearchHintsResponse = models.APISearchHintsResponse{
	SearchHints:      []models.APIItem{},
	TotalRecordCount: 0,
}
