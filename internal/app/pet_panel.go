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
	"bytes"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/vorbis"
	"github.com/gopxl/beep/v2/wav"
)

type petPanel struct {
	petWindow *mygo.Window
	app       *app
	self      *mygo.Window
	pet       *pet

	playing *ui.Signal[bool]
	dark    *ui.Signal[bool]

	audioFormat beep.Format
}

func newPetPanel() *petPanel {
	return &petPanel{
		petWindow: nil,
		pet:       nil,
		app:       nil,
		self:      nil,
		playing:   ui.NewSignal(true),
		dark:      ui.NewSignal(false),
	}
}

func (p *petPanel) view() {
	p.dark.Set(ui.Current().Theme().Dark)
	ui.Effect(func() {
		if p.dark.Get() {
			ui.Current().SetTheme(ui.DarkTheme())
		} else {
			ui.Current().SetTheme(ui.LightTheme())
		}
	})

	ui.Column().Style(petPanelStyle).DragWindow().Children(func() {
		ui.DynamicOn(p.playing.Get, func(playing bool) {
			if playing {
				ui.Column().Style(s.Of(s.Height(s.Fill), s.Gap(10))).Children(func() {
					ui.Button("停止").OnClick(func() {
						p.playing.Set(false)
						speaker.Clear()
						oldGIF := p.pet.gif.Peek()
						p.pet.gif.Set(changeGIF())
						oldGIF.Close()
					})
				})
			} else {
				ui.Column().Style(s.Of(s.Height(s.Fill), s.Gap(10))).Children(func() {
					ui.Button("互动").OnClick(func() {
						go func() {
							data, err := audioFS.ReadFile(audioGeneralGreeting[rand.IntN(15)])
							if err == nil {
								reader := io.NopCloser(bytes.NewReader(data))
								var streamer beep.Streamer
								streamer, format, err := vorbis.Decode(reader)
								if err != nil {
									mygo.Dialog.Error("Error", err.Error())
									return
								}
								if format != p.audioFormat {
									streamer = beep.Resample(4, format.SampleRate, p.audioFormat.SampleRate, streamer)
								}
								defer speaker.Clear()

								p.self.Update(func() {
									p.playing.Set(true)
									oldGIF := p.pet.gif.Peek()
									p.pet.gif.Set(changeGIF())
									oldGIF.Close()
								})

								done := make(chan bool)
								speaker.Play(beep.Seq(streamer, beep.Callback(func() {
									done <- true
								})))
								<-done
								p.self.Update(func() {
									p.playing.Set(false)
									oldGIF := p.pet.gif.Peek()
									p.pet.gif.Set(changeGIF())
									oldGIF.Close()
								})
							}
						}()
					})
					ui.Button("送礼物").OnClick(func() {
						go func() {
							data, err := audioFS.ReadFile(audioGift[rand.IntN(2)])
							if err == nil {
								reader := io.NopCloser(bytes.NewReader(data))
								var streamer beep.Streamer
								streamer, format, err := vorbis.Decode(reader)
								if err != nil {
									mygo.Dialog.Error("Error", err.Error())
									return
								}
								if format != p.audioFormat {
									streamer = beep.Resample(4, format.SampleRate, p.audioFormat.SampleRate, streamer)
								}
								defer speaker.Clear()

								p.self.Update(func() {
									p.playing.Set(true)
									oldGIF := p.pet.gif.Peek()
									p.pet.gif.Set(changeGIF())
									oldGIF.Close()
								})

								done := make(chan bool)
								speaker.Play(beep.Seq(streamer, beep.Callback(func() {
									done <- true
								})))
								<-done
								p.self.Update(func() {
									p.playing.Set(false)
									oldGIF := p.pet.gif.Peek()
									p.pet.gif.Set(changeGIF())
									oldGIF.Close()
								})
							}
						}()
					})
					ui.Button("听歌").OnClick(func() {
						go func() {
							files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
								Title:    "选择音乐文件",
								Filters:  []mygo.FileFilter{{Name: "Musics", Extensions: []string{"wav", "mp3", "flac", "ogg"}}},
								Multiple: false,
							})
							if err == nil && len(files) > 0 {
								file := files[0]
								f, err := os.Open(file)
								if err != nil {
									mygo.Dialog.Error("Error", err.Error())
									return
								}
								defer f.Close()

								var streamer beep.Streamer
								var format beep.Format
								if strings.Contains(file, "mp3") {
									streamer, format, err = mp3.Decode(f)
								} else if strings.Contains(file, "wav") {
									streamer, format, err = wav.Decode(f)
								} else if strings.Contains(file, "flac") {
									streamer, format, err = flac.Decode(f)
								} else {
									streamer, format, err = vorbis.Decode(f)
								}
								if err != nil {
									mygo.Dialog.Error("Error", err.Error())
									return
								}
								defer speaker.Clear()
								if format != p.audioFormat {
									streamer = beep.Resample(4, format.SampleRate, p.audioFormat.SampleRate, streamer)
								}

								p.self.Update(func() {
									p.self.Hide()
									p.playing.Set(true)
									oldGIF := p.pet.gif.Peek()
									p.pet.gif.Set(getSingGIF())
									oldGIF.Close()
								})

								done := make(chan bool)
								speaker.Play(beep.Seq(streamer, beep.Callback(func() {
									done <- true
								})))
								<-done
								p.self.Update(func() {
									p.playing.Set(false)
									oldGIF := p.pet.gif.Peek()
									p.pet.gif.Set(changeGIF())
									oldGIF.Close()
								})
							}
						}()
					})
				})
			}
		})
		ui.Divider()
		ui.Text("大小").Style(title)
		ui.Row().Style(s.Of(s.Gap(10), s.Width(s.Fill))).Children(func() {
			ui.Button("-").OnClick(func() {
				w, h := p.petWindow.Size()
				w -= 10
				h -= 10
				p.petWindow.SetSize(w, h)
			})
			ui.Button("+").OnClick(func() {
				w, h := p.petWindow.Size()
				w += 10
				h += 10
				p.petWindow.SetSize(w, h)
			})
		})
		ui.Divider()
		ui.Button("关闭面板").OnClick(func() {
			p.self.Hide()
		})
		ui.Button("退出桌宠").Style(dangerButton).OnClick(func() {
			p.app.petDestroyed.Set(true)
			speaker.Clear()
			p.petWindow.Close()
			p.self.Close()
		})
	})
}

func (p *petPanel) onStart() {
	go func() {
		data, err := audioFS.ReadFile(audioGreet[rand.IntN(2)])
		if err == nil {
			reader := io.NopCloser(bytes.NewReader(data))
			streamer, format, err := vorbis.Decode(reader)
			if err != nil {
				mygo.Dialog.Error("Error", err.Error())
				return
			}
			speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
			defer speaker.Clear()

			p.audioFormat = format

			done := make(chan bool)
			speaker.Play(beep.Seq(streamer, beep.Callback(func() {
				done <- true
			})))
			<-done
			p.self.Update(func() {
				p.playing.Set(false)
				oldGIF := p.pet.gif.Peek()
				p.pet.gif.Set(changeGIF())
				oldGIF.Close()
			})
		}
	}()
}
