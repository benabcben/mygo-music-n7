package app

import (
	"testing"

	"mygo-music/internal/local"
	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

func TestPruneLocalTrackFromUI(t *testing.T) {
	trKeep := music.Track{ID: "keep", Source: local.ID, Name: "Keep Song"}
	trDrop := music.Track{ID: "drop", Source: local.ID, Name: "Drop Song"}

	lib := &library{
		id:        local.ID,
		home:      &music.Browse{Sections: []music.Section{{Tracks: []music.Track{trKeep, trDrop}}}},
		recent:    []music.Track{trDrop, trKeep},
		likedList: []music.Track{trKeep, trDrop},
		liked:     map[string]bool{"keep": true, "drop": true},
		browses: map[string]*browseData{
			"songs": {page: &music.Browse{Sections: []music.Section{{Tracks: []music.Track{trKeep, trDrop}}}}},
		},
		playlists: map[string]*music.Playlist{
			"p1": {ID: "p1", Tracks: []music.Track{trDrop, trKeep}, TrackCount: 2},
		},
		albums: map[string]*albumData{
			"a1": {album: &music.AlbumPage{Tracks: []music.Track{trKeep, trDrop}}},
		},
		artists: map[string]*artistData{
			"ar1": {page: &music.ArtistPage{Tracks: []music.Track{trDrop, trKeep}}},
		},
		searches: map[route]*searchData{
			{page: pageSearch, src: local.ID, query: "Song"}: {res: music.SearchResult{Tracks: []music.Track{trKeep, trDrop}}},
		},
	}

	pl := player.New(func(fn func()) {})
	pl.PlayQueue([]music.Track{trKeep, trDrop}, 0)

	a := &app{
		libs:    []*library{lib},
		library: lib,
		pl:      pl,
		postFn:  func(fn func()) { fn() },
	}

	a.pruneLocalTrackFromUI("drop")

	if got := lib.browses["songs"].page.Sections[0].Tracks; len(got) != 1 || got[0].ID != "keep" {
		t.Fatalf("browses[songs] = %+v", got)
	}
	if got := lib.home.Sections[0].Tracks; len(got) != 1 || got[0].ID != "keep" {
		t.Fatalf("home = %+v", got)
	}
	if len(lib.recent) != 1 || lib.recent[0].ID != "keep" {
		t.Fatalf("recent = %+v", lib.recent)
	}
	if len(lib.likedList) != 1 || lib.likedList[0].ID != "keep" || lib.liked["drop"] {
		t.Fatalf("liked = %+v, %v", lib.likedList, lib.liked)
	}
	if pl1 := lib.playlists["p1"]; len(pl1.Tracks) != 1 || pl1.TrackCount != 1 || pl1.Tracks[0].ID != "keep" {
		t.Fatalf("playlist = %+v", pl1)
	}
	if al := lib.albums["a1"].album; len(al.Tracks) != 1 || al.Tracks[0].ID != "keep" {
		t.Fatalf("album = %+v", al)
	}
	if ar := lib.artists["ar1"].page; len(ar.Tracks) != 1 || ar.Tracks[0].ID != "keep" {
		t.Fatalf("artist = %+v", ar)
	}
	for _, sd := range lib.searches {
		if len(sd.res.Tracks) != 1 || sd.res.Tracks[0].ID != "keep" {
			t.Fatalf("search = %+v", sd.res.Tracks)
		}
	}
	if q := a.pl.Queue(); len(q) != 1 || q[0].ID != "keep" {
		t.Fatalf("player queue = %+v", q)
	}
}
