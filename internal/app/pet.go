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
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type pet struct {
	panel *mygo.Window
	self  *mygo.Window

	gif *ui.Signal[*ui.VideoPlayer]
}

func newPet() *pet {
	return &pet{
		panel: nil,
		self:  nil,
		gif:   ui.NewSignal(helloGIF),
	}
}

func (p *pet) view() {
	c := ui.Current()
	c.Root().Style(s.Of(s.Background(s.Transparent)))
	ui.DynamicOn(p.gif.Get, func(g *ui.VideoPlayer) {
		ui.Video(g).Style(s.Of(s.Size(s.Fill))).DragWindow().ContextMenu(func(m *ui.Menu) {}).OnWindowDoubleClick(func() {}).OnMenuPress(func(at ui.Point) {
			if p.panel.IsVisible() {
				p.panel.Hide()
			} else {
				p.panel.Show()
				x, y := p.self.Position()
				w, h := p.panel.Size()
				x -= w
				y -= h
				p.panel.SetPosition(x, y)
			}
		})
	})
}
