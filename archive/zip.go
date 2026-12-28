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

package archive

import (
	"archive/zip"
	"errors"
	"fmt"
	"github.com/mappu/miqt/qt6"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// A comic page image is orders of magnitude smaller than this. The cap keeps
// a hostile archive whose header lies about its uncompressed size (zip64
// allows 2^64-1) from crashing the reader in make().
const maxImageEntryBytes = 1 << 29 // 512 MiB

type Zip struct {
	files  []*zip.File // File elements sorted by their Names
	reader *zip.ReadCloser
	name   string // Name of the Zip file
	path   string
}

type zipfile []*zip.File

func (p zipfile) Len() int           { return len(p) }
func (p zipfile) Less(i, j int) bool { return strcmp(p[i].Name, p[j].Name, true) }
func (p zipfile) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }

/* Reads filenames from a given zip archive, and sorts them */
func NewZip(name string) (*Zip, error) {
	var err error

	ar := new(Zip)

	ar.name = filepath.Base(name)
	ar.path = name
	ar.reader, err = zip.OpenReader(name)
	if err != nil {
		return nil, err
	}
	ar.files = make([]*zip.File, 0, len(ar.reader.File))

	for _, f := range ar.reader.File {
		if ExtensionMatch(f.Name, ImageExtensions) == false {
			continue
		}
		ar.files = append(ar.files, f)
	}

	if len(ar.files) == 0 {
		ar.reader.Close()
		return nil, errors.New(ar.name + ": no images in the zip file")
	}

	sort.Sort(zipfile(ar.files))

	return ar, nil
}

func (ar *Zip) checkbounds(i int) error {
	if i < 0 || i >= len(ar.files) {
		return ErrBounds
	}
	return nil
}

func (ar *Zip) Load(i int, autorotate bool) (*qt6.QImage, error) {
	if err := ar.checkbounds(i); err != nil {
		return nil, err
	}

	f, err := ar.files[i].Open()
	if err != nil {
		return nil, err
	}

	defer f.Close()

	// Never trust the entry's declared UncompressedSize64: a hostile archive
	// can claim 2^64-1 and crash make() before a single byte is read. Read
	// bounded instead.
	data, err := io.ReadAll(io.LimitReader(f, maxImageEntryBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxImageEntryBytes {
		return nil, fmt.Errorf("%s: image entry exceeds %d bytes", ar.name, maxImageEntryBytes)
	}

	return LoadQImage(data, filepath.Ext(ar.files[i].Name), autorotate)
}

func (ar *Zip) Name(i int) (string, error) {
	if err := ar.checkbounds(i); err != nil {
		return "", err
	}

	return ar.files[i].Name, nil
}

func (ar *Zip) Len() int {
	return len(ar.files)
}

func (ar *Zip) Locate(name string) int {
	for i, f := range ar.files {
		if strings.EqualFold(f.Name, name) {
			return i
		}
	}
	return -1
}

func (ar *Zip) Reload() (bool, error) {
	reader, err := zip.OpenReader(ar.path)
	if err != nil {
		return false, err
	}
	var newFiles []*zip.File
	for _, f := range reader.File {
		if !ExtensionMatch(f.Name, ImageExtensions) {
			continue
		}
		newFiles = append(newFiles, f)
	}
	sort.Sort(zipfile(newFiles))

	if len(newFiles) == len(ar.files) {
		equal := true
		for i := range newFiles {
			if newFiles[i].Name != ar.files[i].Name || newFiles[i].CRC32 != ar.files[i].CRC32 {
				equal = false
				break
			}
		}
		if equal {
			reader.Close()
			return false, nil
		}
	}

	if ar.reader != nil {
		ar.reader.Close()
	}
	ar.reader = reader
	ar.files = newFiles
	return true, nil
}

func (ar *Zip) Close() error {
	if ar.reader != nil {
		return ar.reader.Close()
	}
	return nil
}
