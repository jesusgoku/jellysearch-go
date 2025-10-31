package constants

import "github.com/jesusgoku/jellysearch-go/models"

var EmptyResponse models.APIItemsResponse = models.APIItemsResponse{
	Items:            []models.APIItem{},
	TotalRecordCount: 0,
	StartIndex:       0,
}
