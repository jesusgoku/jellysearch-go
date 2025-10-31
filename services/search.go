package services

import (
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/jesusgoku/jellysearch-go/constants"
	"github.com/jesusgoku/jellysearch-go/models"
	"github.com/jesusgoku/jellysearch-go/utils"
	"github.com/meilisearch/meilisearch-go"
)

type SearchOptions struct {
	Path          string
	SearchTerm    *string
	Authorization *string
	LegacyToken   *string
	Query         url.Values
	Limit         *int64
	UserId        *string
}

func (c *ServicesContext) Search(options SearchOptions) interface{} {
	if options.Authorization == nil {
		slog.Warn("Received request without Authorization header")

		return constants.EmptyResponse
	}

	// If not searching, proxy directly for reverse proxies that cannot filter by query parameter
	// Genres are currently not supported
	if options.SearchTerm == nil || strings.HasSuffix(options.Path, "/Genres") {
		// If the search term is empty, we will proxy directly
		slog.Info("Proxying non-search request")

		res := c.JellyfinRequest(JellyfinRequestOptions{
			Authorization: *options.Authorization,
			LegacyToken:   options.LegacyToken,
			Path:          options.Path,
			Query:         options.Query,
		})

		if res == nil {
			return constants.EmptyResponse
		}

		return res
	}

	// Get all query arguments to pass along to Jellyfin
	// Remove searchTerm since we already searched
	// Remove sortBy and sortOrder since we want to display results as Meilisearch returns them
	// Remove limit since we are requesting by specific IDs and don't want Jellyfin to remove some of them
	options.Query.Del("searchTerm")
	options.Query.Del("sortBy")
	options.Query.Del("sortOrder")
	options.Query.Del("limit")

	// The default limit for search results as to not request too many IDs from Jellyfin
	// The default limit can't be exceeded but it can be reduced
	var limit int64 = 20

	// Override the limit if it is less than the value defined above
	if options.Limit != nil && *options.Limit < limit {
		limit = *options.Limit
	}

	var includeItemTypes []string

	if options.Query.Has("includeItemTypes") {
		includeItemTypes = options.Query["includeItemTypes"]
	}

	var filteredTypes []string = []string{}
	var additionalFilters []string = []string{}

	if len(includeItemTypes) == 0 {
		// Handle direct endpoints and their types
		if strings.HasSuffix(options.Path, "/Persons") {
			filteredTypes = append(filteredTypes, "MediaBrowser.Controller.Entities.Person")
		} else if strings.HasSuffix(options.Path, "/Artists") {
			filteredTypes = append(filteredTypes, "MediaBrowser.Controller.Entities.Audio.MusicArtist")
		} else if strings.HasSuffix(options.Path, "/AlbumArtists") {
			filteredTypes = append(filteredTypes, "MediaBrowser.Controller.Entities.Audio.MusicArtist")
			additionalFilters = append(additionalFilters, "isFolder = 1")
		} else if strings.HasSuffix(options.Path, "/Genres") {
			filteredTypes = append(filteredTypes, "MediaBrowser.Controller.Entities.Genre") // TODO: Handle genre search properly
		}
	} else {
		// Get item type(s) from URL
		for _, shortType := range includeItemTypes {
			fullType := utils.GetFullItemType(shortType)

			if fullType == nil {
				slog.Warn(fmt.Sprintf("Got invalid type: %s", shortType))
			} else {
				filteredTypes = append(filteredTypes, *fullType)
			}
		}
	}

	items := make([]models.MeiliItem, 0)

	if len(filteredTypes) > 0 {
		// Loop through each requested type and search
		for _, filteredType := range filteredTypes {
			filter := fmt.Sprintf("type = %s", filteredType)

			if len(additionalFilters) > 0 {
				filter += " AND " + strings.Join(additionalFilters, " AND ")
			}

			searchRequest := &meilisearch.SearchRequest{
				Filter: filter,
				Limit:  limit,
			}
			res, err := c.Index.Search(*options.SearchTerm, searchRequest)
			if err != nil {
				slog.Error(fmt.Sprintf("%s", err))
				return constants.EmptyResponse
			}

			typeItems := make([]models.MeiliItem, 0)
			if err := res.Hits.DecodeInto(&typeItems); err != nil {
				return constants.EmptyResponse
			}
			items = append(items, typeItems[:]...)
		}
	} else {
		res, err := c.Index.Search(*options.SearchTerm, &meilisearch.SearchRequest{
			Limit: limit,
		})
		if err != nil {
			slog.Error(fmt.Sprintf("%s", err))
			return constants.EmptyResponse
		}

		if err := res.Hits.DecodeInto(&items); err != nil {
			slog.Error(fmt.Sprintf("%s", err))
			return constants.EmptyResponse
		}
	}

	if len(items) > 0 {
		slog.Info(fmt.Sprintf("Proxying search request with %d results", len(items)))

		IDs := []string{}
		for _, item := range items {
			IDs = append(IDs, strings.ReplaceAll(*item.Guid, "-", ""))
		}

		options.Query.Add("ids", strings.Join(IDs, ","))

		isSearchHints := strings.HasSuffix(options.Path, "/Search/Hints")

		if isSearchHints {
			options.Query.Add("fields", "PrimaryImageAspectRation")
		}

		res := c.JellyfinSearchRequest(JellyfinSearchRequestOptions{
			Authorization: *options.Authorization,
			LegacyToken:   options.LegacyToken,
			Query:         options.Query,
			UserId:        options.UserId,
		})

		if res == nil {
			if isSearchHints {
				return constants.EmptySearchHintsResponse
			} else {
				return constants.EmptyResponse
			}
		}

		if !isSearchHints {
			return res
		}

		if v, ok := res["TotalRecordCount"].(int); ok && v == 0 {
			return constants.EmptySearchHintsResponse
		}

		if Items, ok := res["Items"].([]interface{}); ok {
			for i := range Items {

				if Item, ok := Items[i].(map[string]interface{}); ok {

					if ImageTags, ok := Item["ImageTags"].(map[string]interface{}); ok {
						if Primary, ok := ImageTags["Primary"]; ok {
							Item["PrimaryImageTag"] = Primary
							Item["ImageTags"] = nil
						}
					}

					// Try to get the parent back drop first and overwrite it if a item backdrop is available as well
					// BackdropImageTag sometimes does not get returned on the Items endpoint
					if ParentBackdropImageTags, ok := Item["ParentBackdropImageTags"].([]interface{}); ok && len(ParentBackdropImageTags) > 0 {
						Item["BackdropImageTag"] = ParentBackdropImageTags[0]
						Item["ParentBackdropImageTags"] = nil
					}

					if BackdropImageTags, ok := Item["BackdropImageTags"].([]interface{}); ok && len(BackdropImageTags) > 0 {
						Item["BackdropImageTag"] = BackdropImageTags[0]
						Item["BackdropImageTags"] = nil
					}

					if AlbumId, ok := Item["AlbumId"]; ok && AlbumId != nil {
						Item["BackdropImageItemId"] = AlbumId
					} else if ParentBackdropItemId, ok := Item["ParentBackdropItemId"]; ok && ParentBackdropItemId != nil {
						Item["BackdropImageItemId"] = ParentBackdropItemId
						Item["ParentBackdropItemId"] = nil
					} else {
						Item["BackdropImageItemId"] = Item["Id"]
					}

					if SeriesName, ok := Item["SeriesName"]; ok && SeriesName != nil {
						Item["Series"] = SeriesName
						Item["SeriesName"] = nil
					}

					Item["ItemId"] = Item["Id"]
					Item["IsFolder"] = nil
					Item["BackdropImageTags"] = nil
				}
			}
		}

		return res
	}

	slog.Info("No hits, not proxying")
	return constants.EmptyResponse
}
