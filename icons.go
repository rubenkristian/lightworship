package main

import (
	"embed"
	"io/fs"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/icons/*.svg
var assets embed.FS

var (
	FileOpen  *ui.SVG
	Monitor   *ui.SVG
	Live      *ui.SVG
	Blank     *ui.SVG
	Gear      *ui.SVG
	Foldback  *ui.SVG
	Clear     *ui.SVG
	Up        *ui.SVG
	Down      *ui.SVG
	Left      *ui.SVG
	Right     *ui.SVG
	Scripture *ui.SVG
	Image     *ui.SVG
	Song      *ui.SVG
)

func LoadFS(fsys fs.FS) error {
	var err error
	if FileOpen, err = load(fsys, "file-open.svg"); err != nil {
		return err
	}
	if Monitor, err = load(fsys, "monitor.svg"); err != nil {
		return err
	}
	if Live, err = load(fsys, "live.svg"); err != nil {
		return err
	}
	if Blank, err = load(fsys, "blank.svg"); err != nil {
		return err
	}
	if Gear, err = load(fsys, "gear-setting.svg"); err != nil {
		return err
	}
	if Foldback, err = load(fsys, "foldback-display.svg"); err != nil {
		return err
	}
	if Clear, err = load(fsys, "clear.svg"); err != nil {
		return err
	}
	if Up, err = load(fsys, "up.svg"); err != nil {
		return err
	}
	if Down, err = load(fsys, "down.svg"); err != nil {
		return err
	}
	if Left, err = load(fsys, "left.svg"); err != nil {
		return err
	}
	if Right, err = load(fsys, "right.svg"); err != nil {
		return err
	}
	if Scripture, err = load(fsys, "scripture.svg"); err != nil {
		return err
	}
	if Image, err = load(fsys, "image.svg"); err != nil {
		return err
	}
	if Song, err = load(fsys, "song.svg"); err != nil {
		return err
	}
	return nil
}

func load(fsys fs.FS, name string) (*ui.SVG, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	return ui.MustParseSVG(data), nil
}
