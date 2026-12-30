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
	"log"
	"os"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/gopxl/beep/v2/speaker"
)

func Run() {
	if runtime.GOOS == "linux" {
		os.Setenv("GDK_BACKEND", "x11")
	}

	setupResources()

	a := newApp()
	p := newPet()
	panel := newPetPanel()

	panel.pet = p
	panel.app = a
	a.panel = panel

	mygo.App.WhenReady(func() {
		p.panel = mygo.NewWindow(mygo.WindowOptions{
			Frameless: true,
			Width:     300,
			Height:    600,
			StateKey:  "petpanel",
			Hidden:    true,
			Content:   ui.View(panel.view),
		})
		a.pet = mygo.NewWindow(mygo.WindowOptions{
			Frameless:     true,
			Width:         200,
			Height:        200,
			Transparent:   true,
			AlwaysOnTop:   true,
			DisableResize: true,
			DisableShadow: true,
			StateKey:      "pet",
			Content:       ui.View(p.view),
		})
		p.self = a.pet
		panel.petWindow = a.pet
		panel.self = p.panel
		a.self = mygo.NewWindow(mygo.WindowOptions{
			TitleBarStyle: mygo.TitleBarHidden,
			Width:         480,
			Height:        360,
			MinWidth:      320,
			MinHeight:     280,
			StateKey:      "main",
			Content:       ui.View(a.view),
		})
		a.self.OnClose(func(e *mygo.CloseEvent) {
			if !a.pet.IsVisible() {
				a.pet.Close()
				a.panel.self.Close()
			}
		})
	})

	panel.onStart()
	defer speaker.Close()

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
