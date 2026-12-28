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
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	ConfigDir           = ".config/gomics" // relative to user's home
	ConfigFile          = "config"         // relative to config dir
	ImageDir            = "images"         // relative to config dir
	PNGCompressionLevel = 5
	ThumbnailSize       = 128
	MaxRecent           = 8
)

type Config struct {
	ZoomMode            string
	ZoomLevel           int
	Enlarge             bool
	Shrink              bool
	LastDirectory       string
	Fullscreen          bool
	WindowWidth         int
	WindowHeight        int
	NSkip               int
	Random              bool
	Seamless            bool
	HFlip               bool
	VFlip               bool
	Rotation            int
	DoublePage          bool
	MangaMode           bool
	OneWide             bool
	SingleCover         bool
	EmbeddedOrientation bool
	Interpolation       int
	ImageDiffThres      float32
	SceneScanSkip       int
	SmartScroll         bool
	Bookmarks           []Bookmark
	HideIdleCursor      bool
	UseBackgroundColor  bool
	BackgroundColor     string
	Recent              []string
}

func (c *Config) Load(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	d := json.NewDecoder(f)
	if err = d.Decode(c); err != nil {
		return err
	}

	return nil
}

// Save writes the config to a temporary file and renames it over path, so that
// an interrupted or failed write can't destroy the existing config.
func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "\t")
	if err != nil {
		return err
	}

	// Write through a symlinked config rather than replacing the link.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}

	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // no-op once renamed

	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(0644)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (c *Config) Defaults() {
	c.ZoomMode = "BestFit"
	c.ZoomLevel = 100
	c.Rotation = 0
	c.Shrink = true
	c.Enlarge = false
	c.WindowWidth = 640
	c.WindowHeight = 480
	c.NSkip = 10
	c.Seamless = true
	c.Interpolation = 1
	c.EmbeddedOrientation = true
	c.ImageDiffThres = 0.4
	c.SceneScanSkip = 5
	c.SmartScroll = true
	c.HideIdleCursor = true
	c.UseBackgroundColor = false
	c.BackgroundColor = "#000000"
}
