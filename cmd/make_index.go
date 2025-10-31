package cmd

import (
	"log"
	"os"

	"github.com/jesusgoku/jellysearch-go/services"
	"github.com/jesusgoku/jellysearch-go/utils"
	"github.com/meilisearch/meilisearch-go"
	"github.com/spf13/cobra"
)

func MakeIndexCmd(cmd *cobra.Command, args []string) {
	jellyfinConfigDir := utils.GetenvWithDefault("JELLYFIN_CONFIG_DIR", "/config")
	jellyfinURl := utils.GetenvWithDefault("JELLYFIN_URL", "http://jellyfin:8096")
	meiliUrl := utils.GetenvWithDefault("MEILI_URL", "http://meilisearch:7700")
	meiliMasterKey := os.Getenv("MEILI_MASTER_KEY")

	client := meilisearch.New(meiliUrl, meilisearch.WithAPIKey(meiliMasterKey))
	index := client.Index("items")

	c := services.ServicesContext{
		Client:            client,
		Index:             index,
		MeiliUrl:          meiliUrl,
		MeiliMasterKey:    meiliMasterKey,
		JellyfinUrl:       jellyfinURl,
		JellyfinConfigDir: jellyfinConfigDir,
	}

	if err := c.MakeIndex(); err != nil {
		log.Fatal(err)
	}
}
