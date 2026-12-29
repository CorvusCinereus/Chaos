package app

import (
	s "github.com/egoist/mygo/style"
)

var (
	page            = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10, 0, 0, 0))
	title           = s.Of(s.FontSize(20), s.FontWeight(s.Bold))
	titlebar        = s.Of(s.Height(40), s.Width(s.Fill), s.Align(s.Start), s.Padding(0, 12), s.Gap(10))
	petPanelStyle   = s.Of(s.Size(s.Fill), s.Padding(20), s.Gap(10))
	dangerButton    = s.Of(s.Background(s.RGBA(0xF4, 0x43, 0x36, 0xFF)), s.Hover(s.Background(s.RGBA(0xEF, 0x53, 0x50, 0xFF))), s.Pressed(s.Background(s.RGBA(0xB7, 0x1C, 0x1C, 0xFF))))
	userBubble      = s.Of(s.MaxWidth(s.Percent(75)), s.Padding(8, 12), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Radius(10, 10, 0, 10), s.BreakAll(true))
	assistantBubble = s.Of(s.MaxWidth(s.Percent(75)), s.Padding(8, 12), s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.Radius(10, 10, 10, 0), s.BreakAll(true))
)
