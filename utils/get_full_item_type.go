package utils

func GetFullItemType(shortType string) *string {
	var fullType string
	switch shortType {
	case "Movie":
		fullType = "MediaBrowser.Controller.Entities.Movies.Movie"
	case "Episode":
		fullType = "MediaBrowser.Controller.Entities.TV.Episode"
	case "Series":
		fullType = "MediaBrowser.Controller.Entities.TV.Series"
	case "Playlist":
		fullType = "MediaBrowser.Controller.Playlists.Playlist"
	case "MusicAlbum":
		fullType = "MediaBrowser.Controller.Entities.Audio.MusicAlbum"
	case "MusicArtist":
		fullType = "MediaBrowser.Controller.Entities.Audio.MusicArtist"
	case "Audio":
		fullType = "MediaBrowser.Controller.Entities.Audio.Audio"
	case "Video":
		fullType = "MediaBrowser.Controller.Entities.Video"
	case "TvChannel":
		fullType = "MediaBrowser.Controller.LiveTv.LiveTvChannel"
	case "LiveTvProgram":
		fullType = "MediaBrowser.Controller.LiveTv.LiveTvProgram"
	case "PhotoAlbum":
		fullType = "MediaBrowser.Controller.Entities.PhotoAlbum"
	case "Photo":
		fullType = "MediaBrowser.Controller.Entities.Photo"
	case "Person":
		fullType = "MediaBrowser.Controller.Entities.Person"
	case "Book":
		fullType = "MediaBrowser.Controller.Entities.Book"
	case "AudioBook":
		fullType = "MediaBrowser.Controller.Entities.AudioBook"
	case "BoxSet":
		fullType = "MediaBrowser.Controller.Entities.Movies.BoxSet"

	default:
		return nil
	}

	return &fullType
}
