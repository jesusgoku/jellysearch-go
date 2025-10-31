package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"path"

	"github.com/jesusgoku/jellysearch-go/models"
	"github.com/jesusgoku/jellysearch-go/utils"

	// _ "github.com/mattn/go-sqlite3"
	"github.com/meilisearch/meilisearch-go"
	_ "modernc.org/sqlite"
)

type ServicesContext struct {
	Client            meilisearch.ServiceManager
	Index             meilisearch.IndexManager
	JellyfinConfigDir string
	JellyfinUrl       string
	MeiliUrl          string
	MeiliMasterKey    string
}

func (c *ServicesContext) MakeIndex() error {
	slog.Info("Indexing items...")

	updateSettingTask, err := c.Index.UpdateSettings(&meilisearch.Settings{
		// Set filterable attributes
		FilterableAttributes: []string{"type", "parentId", "isFolder"},

		// Set sortable attributes
		SortableAttributes: []string{"communityRating", "criticRating"},

		// Change priority of fields; Meilisearch always use camel case!
		SearchableAttributes: []string{"name", "artists", "albumArtists", "originalTitle", "productionYear", "seriesName", "genres", "tags", "studios", "overview"},

		// We only need the GUID to pass to Jellyfin
		DisplayedAttributes: []string{"guid", "name"},

		// Set ranking rules to add critic rating
		RankingRules: []string{"words", "typo", "proximity", "attribute", "sort", "exactness", "communityRating:desc", "criticRating:desc"},
	})

	if err != nil {
		return err
	}

	if err = utils.WaitForTask(c.Client, updateSettingTask.TaskUID); err != nil {
		return err
	}

	legacy := true
	databasePath := path.Join(c.JellyfinConfigDir, "data", "library.db")

	if !utils.FileExists(databasePath) {
		slog.Info("No library.db available, trying jellyfin.db")

		legacy = false
		databasePath = path.Join(c.JellyfinConfigDir, "data", "jellyfin.db")
	}

	if !utils.FileExists(databasePath) {
		slog.Info("Could not find either library.db or jellyfin.db in config folder.")

		return errors.New("could not find either library.db or jellyfin.db in config folder")
	}

	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_mode=ro", databasePath))
	// db, err := sql.Open("sqlite3", fmt.Sprintf("file:%s?_mode=ro", databasePath))

	if err != nil {
		return err
	}

	defer db.Close()

	var rows *sql.Rows

	if legacy {
		rows, err = db.Query("SELECT guid, type, ParentId, CommunityRating, Name, Overview, ProductionYear, Genres, Studios, Tags, IsFolder, CriticRating, OriginalTitle, SeriesName, Artists, AlbumArtists FROM TypedBaseItems")
	} else {
		rows, err = db.Query("SELECT id, Type, ParentId, CommunityRating, Name, Overview, ProductionYear, Genres, Studios, Tags, IsFolder, CriticRating, OriginalTitle, SeriesName, Artists, AlbumArtists FROM BaseItems")
	}

	if err != nil {
		return err
	}

	defer rows.Close()

	defer rows.Close()

	var meiliItems []models.MeiliItem
	for rows.Next() {
		var sqliteItem models.SQLiteItem

		err = rows.Scan(&sqliteItem.Id, &sqliteItem.Type, &sqliteItem.ParentId, &sqliteItem.CommunityRating, &sqliteItem.Name, &sqliteItem.Overview, &sqliteItem.ProductionYear, &sqliteItem.Genres, &sqliteItem.Studios, &sqliteItem.Tags, &sqliteItem.IsFolder, &sqliteItem.CriticRating, &sqliteItem.OriginalTitle, &sqliteItem.SeriesName, &sqliteItem.Artists, &sqliteItem.AlbumArtists)

		if err != nil {
			slog.Error("Could not add an item to the index, ignoring item")
		}

		meiliItems = append(meiliItems, sqliteItem.ToMeiliItem())
	}

	if err = rows.Err(); err != nil {
		return err
	}

	_, err = c.Index.AddDocumentsInBatches(meiliItems, 5000, meilisearch.StringPtr("guid"))

	if err != nil {
		return err
	}

	slog.Info(fmt.Sprintf("Indexed %d items, it might take a few moments for Meilisearch to finish indexing", len(meiliItems)))

	return nil
}
