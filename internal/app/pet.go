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
