package generator

import (
	"github.com/brianvoe/gofakeit/v7"
)

var categoryStringMusicAliases = map[string]map[string]func() string{
	"album":  traitsStringAlbum,
	"albums": traitsStringAlbum,

	"song":   traitsStringSong,
	"songs":  traitsStringSong,
	"track":  traitsStringSong,
	"tracks": traitsStringSong,
}

var traitsStringAlbum = map[string]func() string{
	"name":  gofakeit.AlbumName,
	"title": gofakeit.AlbumName,
	"label": gofakeit.AlbumLabel,

	"": gofakeit.AlbumName,
}

var traitsStringSong = map[string]func() string{
	"name":      gofakeit.SongName,
	"title":     gofakeit.SongName,
	"track":     gofakeit.SongName,
	"artist":    gofakeit.SongArtist,
	"genre":     gofakeit.SongGenre,
	"albumname": gofakeit.AlbumName,
	"composer":  gofakeit.FirstName,

	"": gofakeit.SongName,
}
