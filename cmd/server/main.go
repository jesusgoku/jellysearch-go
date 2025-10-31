package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jesusgoku/jellysearch-go/services"
	"github.com/jesusgoku/jellysearch-go/utils"
	"github.com/joho/godotenv"
	"github.com/meilisearch/meilisearch-go"
	"github.com/robfig/cron/v3"
)

func PingPongHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}

func MakeSearchHandler(s *services.ServicesContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		searchOptions := services.SearchOptions{
			Path:          c.Request.URL.Path,
			SearchTerm:    nil,
			Authorization: nil,
			LegacyToken:   nil,
			Query:         nil,
			Limit:         nil,
			UserId:        nil,
		}

		if c.Request.URL.Query().Has("searchTerm") {
			searchTerm := c.Query("searchTerm")
			searchOptions.SearchTerm = &searchTerm
		}

		if value, ok := c.Request.Header["X-Emby-Authorization"]; ok {
			searchOptions.Authorization = &value[0]
		} else if value, ok := c.Request.Header["Authorization"]; ok {
			searchOptions.Authorization = &value[0]
		}

		if value, ok := c.Request.Header["X-Mediabrowser-Token"]; ok {
			searchOptions.LegacyToken = &value[0]
		}

		userId, hasUserId := c.Params.Get("userId")
		if hasUserId {
			searchOptions.UserId = &userId
		} else if c.Request.URL.Query().Has("userId") {
			userId = c.Query("userId")
			searchOptions.UserId = &userId
		}

		if c.Request.URL.Query().Has("limit") {
			limit, err := strconv.ParseInt(c.Query("limit"), 10, 64)
			if err == nil {
				searchOptions.Limit = &limit
			}
		}

		searchOptions.Query = c.Request.URL.Query()

		res := s.Search(searchOptions)

		c.JSON(200, res)
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info(fmt.Sprintf("Error loading .env file: %v\n", err))
	}

	jellyfinConfigDir := utils.GetenvWithDefault("JELLYFIN_CONFIG_DIR", "/config")
	jellyfinURl := utils.GetenvWithDefault("JELLYFIN_URL", "http://jellyfin:8096")
	meiliUrl := utils.GetenvWithDefault("MEILI_URL", "http://meilisearch:7700")
	meiliMasterKey := os.Getenv("MEILI_MASTER_KEY")
	indexCron := os.Getenv("INDEX_CRON")
	port := utils.GetenvWithDefault("PORT", "5000")
	debug := utils.GetenvWithDefault("DEBUG", "0")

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

	if indexCron != "" {
		schedule := cron.New()

		if _, err := schedule.AddFunc(indexCron, func() {
			if err := c.MakeIndex(); err != nil {
				slog.Error(fmt.Sprintf("Error running makeIndex: %v", err))
			}
		}); err != nil {
			log.Fatalf("Error setting cron: %v\n", err)
		}

		schedule.Start()
	}

	searchHandler := MakeSearchHandler(&c)

	if debug == "1" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	router.GET("/ping", searchHandler)
	router.GET("/Users/:userId/Items", searchHandler)
	router.GET("/Items", searchHandler)
	router.GET("/Persons", searchHandler)
	router.GET("/Artists/AlbumArtists", searchHandler)
	router.GET("Artists", searchHandler)
	router.GET("/Genres", searchHandler)
	router.GET("/Search/Hints", searchHandler)

	if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Error running http server: %v\n", err)
	}
}
