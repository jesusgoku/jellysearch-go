package models

import "encoding/json"

type MeiliItem struct {
	Guid            *string  `json:"guid,omitempty"`
	Type            *string  `json:"type,omitempty"`
	ParentId        *string  `json:"parentId,omitempty"`
	CommunityRating *float64 `json:"communityRating,omitempty"`
	Name            *string  `json:"name,omitempty"`
	Overview        *string  `json:"overview,omitempty"`
	ProductionYear  *int16   `json:"productionYear,omitempty"`
	Genres          []string `json:"genres,omitempty"`
	Studios         []string `json:"studios,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	IsFolder        *bool    `json:"isFolder,omitempty"`
	CriticRating    *int16   `json:"criticRating,omitempty"`
	OriginalTitle   *string  `json:"originalTitle,omitempty"`
	SeriesName      *string  `json:"seriesName,omitempty"`
	Artists         []string `json:"artists,omitempty"`
	AlbumArtists    []string `json:"albumArtists,omitempty"`
}

func (item *MeiliItem) ToJson() ([]byte, error) {
	b, err := json.Marshal(*item)

	if err != nil {
		return nil, err
	}

	return b, nil
}

func (item *MeiliItem) ToJsonIndent(prefix string, indent string) ([]byte, error) {
	b, err := json.MarshalIndent(*item, prefix, indent)

	if err != nil {
		return nil, err
	}

	return b, nil
}
