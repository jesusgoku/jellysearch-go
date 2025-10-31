package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/jesusgoku/jellysearch-go/models"
	"github.com/jesusgoku/jellysearch-go/utils"
	"github.com/meilisearch/meilisearch-go"
	"github.com/spf13/cobra"
)

func SearchCmd(cmd *cobra.Command, args []string) {
	meiliMasterKey := os.Getenv("MEILI_MASTER_KEY")
	meiliUrl := utils.GetenvWithDefault("MEILI_URL", "http://meilisearch:7700")
	client := meilisearch.New(meiliUrl, meilisearch.WithAPIKey(meiliMasterKey))
	index := client.Index("items")

	searchTerm := args[0]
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
		// data, err := hit.ToJsonIndent("", "  ")

		// if err != nil {
		// 	log.Printf("Error to encoding ...")
		// }

		// fmt.Printf("%s\n", string(data))
		fmt.Printf("%s | %s\n", *hit.Guid, *hit.Name)
	}
}
