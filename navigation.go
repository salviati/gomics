// Copyright (c) 2013-2025 Utkan Güngördü <utkan@freeconsole.org>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <http://www.gnu.org/licenses/>.

package main

import (
	"github.com/mappu/miqt/qt6"
	"github.com/salviati/gomics/archive"
	"github.com/salviati/gomics/imgdiff"
	"math/rand"
	"path/filepath"
	"reflect"
)

func (gui *GUI) Loaded() bool {
	return gui.State.Archive != nil && reflect.ValueOf(gui.State.Archive).IsNil() == false && gui.State.ArchivePath != ""
}

func (gui *GUI) RandomPage() {
	if !gui.Loaded() {
		return
	}

	gui.SetPage(rand.Int() % gui.State.Archive.Len())
}

func (gui *GUI) PreviousPage() {
	if !gui.Loaded() {
		if gui.Config.Seamless {
			gui.PreviousArchive()
		}
		return
	}

	if gui.Config.Random {
		gui.RandomPage()
		return
	}

	n := 1
	if gui.Config.DoublePage && gui.State.ArchivePos > 1 && gui.forceSinglePage() == false {
		n = 2
	}

	if gui.Config.Seamless && gui.State.ArchivePos+1 <= n {
		gui.PreviousArchive()
		return
	}

	gui.SetPage(gui.State.ArchivePos - n)
}

func (gui *GUI) NextPage() {
	if !gui.Loaded() {
		if gui.Config.Seamless {
			gui.NextArchive()
		}
		return
	}

	if gui.Config.Random {
		gui.RandomPage()
		return
	}

	n := 1
	if gui.Config.DoublePage && gui.forceSinglePage() == false {
		n = 2
	}

	// Everything up to the last page is already on screen.
	if gui.State.ArchivePos+n >= gui.State.Archive.Len() {
		if gui.Config.Seamless {
			gui.NextArchive()
		}
		return
	}

	gui.SetPage(gui.State.ArchivePos + n)
}

func (gui *GUI) FirstPage() {
	if !gui.Loaded() {
		return
	}

	gui.SetPage(0)
}

func (gui *GUI) LastPage() {
	if !gui.Loaded() {
		return
	}

	// The unconditional SetPage below lands on the last page; a prior call to
	// Len()-2 was dead (always overwritten) and is gone.
	gui.SetPage(gui.State.Archive.Len() - 1)
}

// ImageHash returns the cached dHash for page n, computing it on demand.
// pixbuf is the *qt6.QImage for the page (or nil to load it fresh).
func (gui *GUI) ImageHash(n int, pixbuf *qt6.QImage) (imgdiff.Hash, bool) {
	if hash, ok := gui.State.ImageHash[n]; ok {
		return hash, true
	}

	if pixbuf == nil {
		var err error
		if pixbuf, err = gui.State.Archive.Load(n, gui.Config.EmbeddedOrientation); err != nil {
			return 0, false
		}
		defer deleteQImage(pixbuf)
	}

	hash := imgdiff.DHash(pixbuf)
	gui.State.ImageHash[n] = hash
	return hash, true
}

func (gui *GUI) NextScene()     { gui.stepScene(1) }
func (gui *GUI) PreviousScene() { gui.stepScene(-1) }

// stepScene goes to the nearest page in direction dir (+1 or -1) that starts a
// different scene, i.e. whose hash differs enough from the current page's.
func (gui *GUI) stepScene(dir int) {
	if !gui.Loaded() || gui.State.QImageL == nil {
		return
	}

	pos := gui.State.ArchivePos
	remaining := pos
	if dir > 0 {
		remaining = gui.State.Archive.Len() - 1 - pos
	}

	hash := imgdiff.DHash(gui.State.QImageL)
	off := findScene(remaining, gui.Config.SceneScanSkip, func(off int) (differs, ok bool) {
		h, ok := gui.ImageHash(pos+dir*off, nil)
		return float32(imgdiff.Distance(hash, h))/64 > gui.Config.ImageDiffThres, ok
	})
	if off > 0 {
		gui.setPage(pos + dir*off)
	}
}

// findScene returns the offset (1..remaining) of the next scene change, or 0 if
// there is none or a page can't be read. It samples every skip-th page, always
// including the last one, then walks back from the first page that differs to
// the start of its scene.
func findScene(remaining, skip int, differs func(off int) (differs, ok bool)) int {
	if skip < 1 || remaining <= skip {
		skip = 1
	}

	same := 0 // farthest sampled offset known to be in the current scene
	for same < remaining {
		off := 1
		if same > 0 {
			off = min(same+skip, remaining)
		}
		d, ok := differs(off)
		if !ok {
			return 0
		}
		if !d {
			same = off
			continue
		}

		for off-1 > same {
			d, ok := differs(off - 1)
			if !ok {
				return 0
			}
			if !d {
				break
			}
			off--
		}
		return off
	}
	return 0
}

// NextArchive loads the archive after the current one in its directory.
// ArchivePath is absolute (canonicalized at load time), so dir/name split
// from it resolve independently of the process cwd. On a boundary or when
// the current archive is gone it stays put and surfaces the reason.
func (gui *GUI) NextArchive() error {
	dir, name := filepath.Split(gui.State.ArchivePath)
	newname, err := archive.ArchiveStep(dir, name, 1)
	if err != nil {
		gui.ShowError(err.Error())
		return err
	}

	gui.LoadArchive(newname, false)
	return nil
}

// PreviousArchive loads the archive before the current one and lands on its
// last page. See NextArchive for the boundary / not-found handling.
func (gui *GUI) PreviousArchive() error {
	dir, name := filepath.Split(gui.State.ArchivePath)
	newname, err := archive.ArchiveStep(dir, name, -1)
	if err != nil {
		gui.ShowError(err.Error())
		return err
	}

	gui.LoadArchive(newname, false)
	gui.LastPage()
	return nil
}

func (gui *GUI) SkipForward() {
	gui.SetPage(gui.State.ArchivePos + gui.Config.NSkip)
}

func (gui *GUI) SkipBackward() {
	gui.SetPage(gui.State.ArchivePos - gui.Config.NSkip)
}
