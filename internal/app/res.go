// Copyright (C) 2026 CorvusCinereus
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, version 3 of the License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"embed"
	"fmt"
	"io/fs"
	"math/rand/v2"

	"github.com/egoist/mygo/ui"
)

//go:embed res/icon.png
var iconPNG []byte
var icon, _ = ui.DecodeBitmap(iconPNG)

//go:embed res/gif
var gifsFS embed.FS
var helloGIF *ui.VideoPlayer

func setupGIFs() error {
	data, err := gifsFS.ReadFile("res/gif/hello.gif")
	if err != nil {
		return err
	}
	decoder, err := ui.NewGIFDecoder(data)
	if err != nil {
		return err
	}
	helloGIF, err = ui.NewVideoPlayer(decoder)
	helloGIF.SetLoop(true).SetMuted(true)
	return nil
}

func getSingGIF() *ui.VideoPlayer {
	data, err := gifsFS.ReadFile("res/gif/sing.gif")
	if err != nil {
		panic(err)
	}
	decoder, err := ui.NewGIFDecoder(data)
	if err != nil {
		panic(err)
	}
	gif, err := ui.NewVideoPlayer(decoder)
	gif.SetLoop(true).SetMuted(true)
	return gif
}

func changeGIF() *ui.VideoPlayer {
	data, err := gifsFS.ReadFile(fmt.Sprintf("res/gif/%d.gif", rand.IntN(7)+1))
	if err != nil {
		panic(err)
	}
	decoder, err := ui.NewGIFDecoder(data)
	if err != nil {
		panic(err)
	}
	gif, err := ui.NewVideoPlayer(decoder)
	if err != nil {
		panic(err)
	}
	gif.SetLoop(true).SetMuted(true)
	return gif
}

//go:embed res/svg
var svgFS embed.FS
var newChatSVG *ui.SVG
var saveSVG *ui.SVG
var settingSVG *ui.SVG
var sendSVG *ui.SVG
var stopSVG *ui.SVG

func setupSVGs() error {
	data, err := svgFS.ReadFile("res/svg/new_chat.svg")
	if err != nil {
		return err
	}
	newChatSVG = ui.MustParseSVG(data)

	data, err = svgFS.ReadFile("res/svg/save.svg")
	if err != nil {
		return err
	}
	saveSVG = ui.MustParseSVG(data)

	data, err = svgFS.ReadFile("res/svg/setting.svg")
	if err != nil {
		return err
	}
	settingSVG = ui.MustParseSVG(data)

	data, err = svgFS.ReadFile("res/svg/send.svg")
	if err != nil {
		return err
	}
	sendSVG = ui.MustParseSVG(data)

	data, err = svgFS.ReadFile("res/svg/stop.svg")
	if err != nil {
		return err
	}
	stopSVG = ui.MustParseSVG(data)

	return nil
}

//go:embed res/audio
var audioFS embed.FS
var audioGeneralGreeting []string
var audioGift []string
var audioGreet []string
var audioIdle []string

func setupAudio() error {
	err := fs.WalkDir(audioFS, "res/audio/General Greeting", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			audioGeneralGreeting = append(audioGeneralGreeting, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	err = fs.WalkDir(audioFS, "res/audio/Gift", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			audioGift = append(audioGift, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	err = fs.WalkDir(audioFS, "res/audio/Greet", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			audioGreet = append(audioGreet, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return fs.WalkDir(audioFS, "res/audio/Idle", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			audioIdle = append(audioIdle, path)
		}
		return nil
	})
}

func setupResources() {
	err := setupGIFs()
	if err != nil {
		panic(err)
	}
	err = setupSVGs()
	if err != nil {
		panic(err)
	}
	err = setupAudio()
	if err != nil {
		panic(err)
	}
}
