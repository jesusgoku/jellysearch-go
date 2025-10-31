package models

import (
	"database/sql"
	"strings"
)

type SQLiteItem struct {
	Id              sql.NullString
	Type            sql.NullString
	ParentId        sql.NullString
	CommunityRating sql.NullFloat64
	Name            sql.NullString
	Overview        sql.NullString
	ProductionYear  sql.NullInt16
	Genres          sql.NullString
	Studios         sql.NullString
	Tags            sql.NullString
	IsFolder        sql.NullBool
	CriticRating    sql.NullInt16
	OriginalTitle   sql.NullString
	SeriesName      sql.NullString
	Artists         sql.NullString
	AlbumArtists    sql.NullString
}

func (item *SQLiteItem) ToMeiliItem() MeiliItem {
	var meiliItem MeiliItem

	if item.Id.Valid {
		meiliItem.Guid = &item.Id.String
	}

	if item.Type.Valid {
		meiliItem.Type = &item.Type.String
	}

	if item.ParentId.Valid {
		meiliItem.ParentId = &item.ParentId.String
	}

	if item.CommunityRating.Valid {
		meiliItem.CommunityRating = &item.CommunityRating.Float64
	}

	if item.Name.Valid {
		meiliItem.Name = &item.Name.String
	}

	if item.Overview.Valid {
		meiliItem.Overview = &item.Overview.String
	}

	if item.ProductionYear.Valid {
		meiliItem.ProductionYear = &item.ProductionYear.Int16
	}

	if item.Genres.Valid {
		meiliItem.Genres = strings.Split(item.Genres.String, "|")
	}

	if item.Studios.Valid {
		meiliItem.Studios = strings.Split(item.Studios.String, "|")
	}

	if item.Tags.Valid {
		meiliItem.Tags = strings.Split(item.Tags.String, "|")
	}

	if item.IsFolder.Valid {
		meiliItem.IsFolder = &item.IsFolder.Bool
	}

	if item.CriticRating.Valid {
		meiliItem.CriticRating = &item.CriticRating.Int16
	}

	if item.OriginalTitle.Valid {
		meiliItem.OriginalTitle = &item.OriginalTitle.String
	}

	if item.SeriesName.Valid {
		meiliItem.SeriesName = &item.SeriesName.String
	}

	if item.Artists.Valid {
		meiliItem.Artists = strings.Split(item.Artists.String, "|")
	}

	if item.AlbumArtists.Valid {
		meiliItem.AlbumArtists = strings.Split(item.AlbumArtists.String, "|")
	}

	return meiliItem
}
