package handlers

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/meilisearch/meilisearch-go"
)

type HandlerContext struct {
	Index meilisearch.IndexManager
}

func (c *HandlerContext) Search(ctx *gin.Context) {
	res, err := c.Index.Search("as", &meilisearch.SearchRequest{
		Limit: 20,
	})

	if err != nil {
		log.Fatal(err)
	}

	for _, item := range res.Hits {
		fmt.Printf("%+v\n", item)
	}
}
