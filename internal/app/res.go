package app

import (
	"embed"
	"io/fs"

	"github.com/egoist/mygo/ui"
)

//go:embed res/icon.png
var iconPNG []byte
var icon, _ = ui.DecodeBitmap(iconPNG)

//go:embed res/gif
var gifsFS embed.FS
var gifs []*ui.VideoPlayer = make([]*ui.VideoPlayer, 0, 7)
var helloGIF *ui.VideoPlayer
var listenGIF *ui.VideoPlayer

func setupGIFs() error {
	return fs.WalkDir(gifsFS, "res/gif", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			data, err := fs.ReadFile(gifsFS, path)
			if err != nil {
				return err
			}
			decoder, err := ui.NewGIFDecoder(data)
			if err != nil {
				return err
			}
			p, err := ui.NewVideoPlayer(decoder)
			if err != nil {
				return err
			}
			p.SetLoop(true).SetMuted(true)
			if d.Name() == "hello.gif" {
				helloGIF = p
			} else if d.Name() == "sing.gif" {
				listenGIF = p
			} else {
				gifs = append(gifs, p)
			}
		}
		return nil
	})
}

//go:embed res/svg
var svgFS embed.FS
var newChatSVG *ui.SVG
var saveSVG *ui.SVG
var settingSVG *ui.SVG
var sendSVG *ui.SVG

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
