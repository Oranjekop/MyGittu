package ui

import native "github.com/egoist/mygo/ui"

const (
	CardRadius     = 8
	panelSpacing   = 10
	controlSpacing = 8
	detailSpacing  = 4
	sidebarWidth   = 36
)

func sidebarWidthFor(windowWidth float32) float32 {
	if windowWidth < 1180 {
		return sidebarWidth
	}
	return 160
}

func ApplyTheme(c *native.Context, fontSize float32) *native.Theme {
	t := *c.Theme()
	t.Font = appFontFamily()
	t.FontSize = fontSize
	t.Spacing = 3.5
	if t.Dark {
		t.Background = native.Hex("#242424")
		t.Surface = native.Hex("#191919")
		t.SurfaceHover = native.Hex("#333333")
		t.SurfacePressed = native.Hex("#404040")
		t.Border = native.Hex("#424242")
		t.Accent = native.Hex("#d9d9d9")
		t.AccentText = native.Hex("#171717")
		t.AccentHover = native.Hex("#ededed")
		t.AccentPressed = native.Hex("#bdbdbd")
	} else {
		t.Background = native.Hex("#ffffff")
		t.Surface = native.Hex("#f1f1f1")
		t.SurfaceHover = native.Hex("#e6e6e6")
		t.SurfacePressed = native.Hex("#dcdcdc")
		t.Border = native.Hex("#d4d4d4")
		t.Accent = native.Hex("#292929")
		t.AccentText = native.Hex("#ffffff")
		t.AccentHover = native.Hex("#414141")
		t.AccentPressed = native.Hex("#161616")
	}
	t.InactiveAccent = t.Accent
	c.SetTheme(&t)
	return &t
}

func roundedTable(c *native.Context, state *native.ListState, columns []native.TableColumn, rows int, cell func(row, column int)) native.Element {
	state.RoundRows = true
	// MyGo lays out the header, divider, and scrollable body as siblings.
	// Keep the separator clear even when a highlighted row scrolls to the top.
	return scrollAtPanelEdge(native.Table(c, state, columns, rows, cell).Gap(controlSpacing))
}

// Put the track in the surrounding panel padding, keeping the content aligned
// with its siblings whether it overflows or fits. Use layout stretch or grow
// so the negative margin can extend the viewport into the panel padding.
func scrollAtPanelEdge(scroll native.Element) native.Element {
	return scroll.MarginEnd(-panelSpacing).PaddingEnd(panelSpacing).
		ScrollbarStyle(native.ScrollbarStyle{TrackWidth: panelSpacing})
}

type fileTabBarState struct {
	scroll   native.ScrollState
	overflow bool
}

func (d *Desktop) fileTabBar(c *native.Context, state *fileTabBarState, tabs func()) {
	const buttonWidth = 28
	reserved := float32(0)
	if state.overflow {
		reserved = 2*buttonWidth + 2*detailSpacing
	}
	native.Row(c).FillWidth().Height(controlHeight(c)+controlSpacing).Padding(0, 0, controlSpacing, 0).
		Gap(detailSpacing).AlignItems(native.Center).Children(func() {
		scroll := native.ScrollHorizontal(c).Grow(1).MinWidth(0).FillHeight().Scrollbars(false).TrackScroll(&state.scroll)
		scroll.Draw(func(*native.Painter, native.Rect) {
			// MaxX measures overflow after any space used by the buttons.
			overflow := state.scroll.MaxX > reserved+0.5
			if overflow != state.overflow {
				state.overflow = overflow
				c.Invalidate()
			}
		})
		scroll.Children(tabs)
		if reserved != 0 {
			left := d.copy("向左滚动标签", "Scroll tabs left")
			right := d.copy("向右滚动标签", "Scroll tabs right")
			offset, end := state.scroll.X, state.scroll.MaxX
			step := max(96, scroll.Bounds().W*0.75)
			if IconButton(c, "", "left", false).Width(buttonWidth).Padding(0).Center().Label(left).Tooltip(left).Disabled(offset <= 0).Clicked() {
				state.scroll.X = max(0, offset-step)
			}
			if IconButton(c, "", "right", false).Width(buttonWidth).Padding(0).Center().Label(right).Tooltip(right).Disabled(offset >= end).Clicked() {
				state.scroll.X = min(end, offset+step)
			}
		}
	})
}

func (d *Desktop) tabContextMenu(tab native.Element, closeAll func()) {
	tab.ContextMenu(func(menu *native.Menu) {
		if menu.Item(d.copy("关闭所有标签", "Close all tabs")).Disabled(d.busy).Chosen() {
			closeAll()
		}
	})
}
