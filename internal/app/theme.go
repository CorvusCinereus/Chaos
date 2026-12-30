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
