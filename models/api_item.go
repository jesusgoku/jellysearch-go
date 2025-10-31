package models

type APIItem struct {
	// For items
	ImageTags               map[string]string `json:"ImageTags,omitempty"`
	BackdropImageTags       []string          `json:"BackdropImageTags,omitempty"`
	ParentBackdropImageTags []string          `json:"ParentBackdropImageTags,omitempty"`
	ParentBackdropItemId    *string           `json:"ParentBackdropItemId,omitempty"`
	SeriesName              *string           `json:"SeriesName,omitempty"`

	// For hints
	ItemId *string `json:"ItemId,omitempty"`

	PrimaryImageTag     *string `json:"PrimaryImageTag,omitempty"`
	BackdropImageTag    *string `json:"BackdropImageTag,omitempty"`
	BackdropImageItemId *string `json:"BackdropImageItemId,omitempty"`

	Series *string `json:"Series,omitempty"`

	// For both
	Id   *string `json:"Id,omitempty"`
	Name *string `json:"Name,omitempty"`

	Type         *string `json:"Type,omitempty"`
	IsFolder     *bool   `json:"IsFolder,omitempty"`
	RunTimeTicks *int64  `json:"RunTimeTicks,omitempty"`
	MediaType    *string `json:"MediaType,omitempty"`

	IndexNumber       *int32 `json:"IndexNumber,omitempty"`
	ParentIndexNumber *int32 `json:"ParentIndexNumber,omitempty"`
	ProductionYear    *int16 `json:"ProductionYear,omitempty"`

	Album       *string  `json:"Album,omitempty"`
	AlbumId     *string  `json:"AlbumId,omitempty"`
	AlbumArtist *string  `json:"AlbumArtist,omitempty"`
	Artists     []string `json:"Artists,omitempty"`

	ChannelId *string `json:"ChannelId,omitempty"`

	PrimaryImageAspectRatio *float64 `json:"PrimaryImageAspectRatio,omitempty"`
}
