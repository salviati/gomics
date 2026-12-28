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

/*
#include <malloc.h>
*/
import "C"

import (
	"bytes"
	"runtime"
	"runtime/debug"

	"github.com/mappu/miqt/qt6"
	"github.com/salviati/gomics/archive"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func wrap(val, low, mod int) int {
	val %= mod
	if val < low {
		val = mod + val
	}
	return val
}

func clamp(val, low, high float64) float64 {
	if val < low {
		val = low
	} else if val > high {
		val = high
	}

	return val
}

func fit(sw, sh, fw, fh int) (int, int) {
	r := float64(sw) / float64(sh)

	var nw, nh float64
	if float64(fw) >= float64(fh)*r {
		nw, nh = float64(fh)*r, float64(fh)
	} else {
		nw, nh = float64(fw), float64(fw)/r
	}
	return int(nw), int(nh)
}

func gc() {
	runtime.GC()
	runtime.GC()
	debug.FreeOSMemory()
	C.malloc_trim(0)
}

func mustLoadQImage(data []byte) *qt6.QImage {
	img := qt6.NewQImage()
	if !img.LoadFromDataWithData(data) {
		panic("failed to load image")
	}
	return img
}

// iconColor is the placeholder color in icons/*.svg that tintedIcon replaces.
const iconColor = "#232629"

// tintedIcon renders svg in the given colors at the usual icon sizes,
// including 22 px at common display scales, so that they stay crisp. It returns
// nil if Qt cannot decode SVG.
func tintedIcon(svg []byte, normal, selected string) *qt6.QIcon {
	ic := qt6.NewQIcon()
	for _, c := range []struct {
		color string
		mode  qt6.QIcon__Mode
	}{
		{normal, qt6.QIcon__Normal},
		{selected, qt6.QIcon__Selected},
	} {
		data := bytes.ReplaceAll(svg, []byte(iconColor), []byte(c.color))
		for _, size := range []int{16, 22, 24, 28, 32, 33, 44, 48, 64, 66} {
			img := renderSVG(data, size)
			if img == nil {
				return nil
			}
			pix := qt6.QPixmap_FromImage(img)
			ic.AddPixmap2(pix, c.mode)
			deleteQPixmap(pix)
			deleteQImage(img)
		}
	}
	return ic
}

func renderSVG(data []byte, size int) *qt6.QImage {
	buf := qt6.NewQBuffer()
	defer buf.Delete()
	buf.SetData(data)
	reader := qt6.NewQImageReader2(buf.QIODevice)
	defer reader.Delete()
	reader.SetFormat([]byte("svg"))
	reader.SetScaledSize(qt6.NewQSize2(size, size))
	img := reader.Read()
	if img == nil || img.Width() <= 0 {
		return nil
	}
	return img
}

var ImageExtensions = archive.ImageExtensions

func deleteQImage(img *qt6.QImage) {
	if img != nil {
		runtime.SetFinalizer(img, nil)
		img.Delete()
	}
}

func deleteQPixmap(pix *qt6.QPixmap) {
	if pix != nil {
		runtime.SetFinalizer(pix, nil)
		pix.Delete()
	}
}
