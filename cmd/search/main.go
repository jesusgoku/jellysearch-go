package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jesusgoku/jellysearch-go/models"
	"github.com/meilisearch/meilisearch-go"
)

func main() {
	masterKey := os.Getenv("MEILI_MASTER_KEY")
	client := meilisearch.New("http://meilisearch:7700", meilisearch.WithAPIKey(masterKey))
	index := client.Index("items")

	searchTerm := os.Args[1]
	searchResult, err := index.Search(searchTerm, &meilisearch.SearchRequest{
		Limit: 20,
	})

	if err != nil {
		log.Fatal(err)
	}

	searchHits := make([]models.MeiliItem, 0)
	if err := searchResult.Hits.DecodeInto(&searchHits); err != nil {
		log.Fatal(err)
	}

	for _, hit := range searchHits {
		data, err := hit.ToJsonIndent("", "  ")

		if err != nil {
			log.Printf("Error to encoding ...")
		}

		fmt.Printf("%s\n", string(data))
	}
}
