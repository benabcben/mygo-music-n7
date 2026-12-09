package app

import (
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/local"
	"mygo-music/internal/music"
)

type localDeleteDialog struct {
	open  bool
	track music.Track
	busy  bool
}

func pruneTrackSlice(tracks []music.Track, id string) []music.Track {
	if len(tracks) == 0 {
		return tracks
	}
	found := false
	for _, t := range tracks {
		if t.Source == local.ID && t.ID == id {
			found = true
			break
		}
	}
	if !found {
		return tracks
	}
	out := make([]music.Track, 0, len(tracks)-1)
	for _, t := range tracks {
		if t.Source == local.ID && t.ID == id {
			continue
		}
		out = append(out, t)
	}
	return out
}

func pruneBrowse(b *music.Browse, id string) {
	if b == nil {
		return
	}
	for i := range b.Sections {
		b.Sections[i].Tracks = pruneTrackSlice(b.Sections[i].Tracks, id)
	}
}

func (a *app) pruneLocalTrackFromUI(id string) {
	if a.pl != nil {
		a.pl.RemoveTrack(local.ID, id)
	}
	if lib := a.libOf(local.ID); lib != nil {
		pruneBrowse(lib.home, id)
		lib.recent = pruneTrackSlice(lib.recent, id)
		lib.likedList = pruneTrackSlice(lib.likedList, id)
		if lib.liked != nil {
			delete(lib.liked, id)
		}
		for _, d := range lib.browses {
			if d != nil {
				pruneBrowse(d.page, id)
			}
		}
		for _, pl := range lib.playlists {
			if pl != nil {
				pl.Tracks = pruneTrackSlice(pl.Tracks, id)
				pl.TrackCount = len(pl.Tracks)
			}
		}
		for _, d := range lib.albums {
			if d != nil && d.album != nil {
				d.album.Tracks = pruneTrackSlice(d.album.Tracks, id)
			}
		}
		for _, d := range lib.artists {
			if d != nil && d.page != nil {
				d.page.Tracks = pruneTrackSlice(d.page.Tracks, id)
			}
		}
		for _, d := range lib.searches {
			if d != nil {
				d.res.Tracks = pruneTrackSlice(d.res.Tracks, id)
			}
		}
	}
	a.redraw()
}

func (a *app) hideLocalTrack(tr music.Track) {
	if a.local == nil || tr.Source != local.ID {
		return
	}
	a.pruneLocalTrackFromUI(tr.ID)
	go func() {
		err := a.local.HideTrack(tr.ID)
		a.post(func() {
			if err != nil {
				a.toast = Tf("Couldn't remove track: %s", err.Error())
				if lib := a.libOf(local.ID); lib != nil {
					a.libraryChanged(lib)
				}
				return
			}
			if lib := a.libOf(local.ID); lib != nil {
				a.libraryChanged(lib)
			}
			a.toast = T("Removed from list")
		})
	}()
}

func (a *app) confirmDeleteLocalTrack(tr music.Track) {
	a.localDelete = localDeleteDialog{open: true, track: tr}
}

func (a *app) deleteLocalTrackFile(tr music.Track) {
	if a.local == nil || tr.Source != local.ID || a.localDelete.busy {
		return
	}
	a.localDelete.busy = true
	if a.pl != nil {
		a.pl.RemoveTrack(local.ID, tr.ID)
	}
	go func() {
		err := a.local.DeleteTrackFile(tr.ID)
		a.post(func() {
			a.localDelete.busy = false
			a.localDelete.open = false
			if err != nil {
				a.toast = Tf("Couldn't delete file: %s", err.Error())
				return
			}
			a.pruneLocalTrackFromUI(tr.ID)
			if lib := a.libOf(local.ID); lib != nil {
				a.libraryChanged(lib)
			}
			a.toast = T("Deleted local file")
		})
	}()
}

func (a *app) localDeleteDialog(c *ui.Context) {
	p := a.pal
	d := &a.localDelete
	ui.DialogBase(c.Key("local-delete-dialog"), &d.open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.55))
		panel.Width(440).MaxWidthPercent(92).Padding(24).Radius(20).Gap(12).
			Background(p.surface).Border(0.5, p.rim).Shadow(0, 24, 64, -12, ui.RGBA(0, 0, 0, 0.55)).
			Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Scale: 0.94}, Exit: &ui.Motion{Scale: 0.96}})
		kickerBadge(c, T("Local Files"), p)
		ui.Text(c, T("Remove or Delete Song")).FontSize(19).FontWeight(800).LetterSpacing(-0.4)
		ui.Text(c, Tf("Choose how to handle “%s”. Removing from the list keeps the file on disk; deleting permanently erases the audio file.", d.track.Name)).
			FontSize(13).TextColor(p.muted).LineHeight(1.45)
		if a.local != nil {
			if pth := a.local.TrackPath(d.track.ID); pth != "" {
				ui.Box(c).Padding(8, 10).Radius(8).Background(p.bg).Border(0.5, p.hairline).Children(func() {
					ui.Text(c, filepath.Base(pth)+" · "+filepath.Dir(pth)).FontSize(11.5).TextColor(p.faint).SingleLine()
				})
			}
		}
		ui.Row(c).Gap(8).Justify(ui.End).Margin(6, 0, 0, 0).Wrap().Children(func() {
			if pillButton(c.Key("cancel"), nil, T("Cancel"), p.surfaceHi, p.text).Border(0.5, p.rim).Disabled(d.busy).Clicked() {
				d.open = false
			}
			if pillButton(c.Key("hide"), nil, T("Remove from List"), p.surfaceHi, p.text).Border(0.5, p.rim).Disabled(d.busy).Clicked() {
				d.open = false
				a.hideLocalTrack(d.track)
			}
			delLabel := T("Delete File Permanently")
			if d.busy {
				delLabel = T("Deleting…")
			}
			if pillButton(c.Key("delete-file"), nil, delLabel, p.accent, p.onAccent).Disabled(d.busy).Clicked() {
				a.deleteLocalTrackFile(d.track)
			}
		})
	})
}
