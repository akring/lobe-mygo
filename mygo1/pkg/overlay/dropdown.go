package overlay

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/display"
	"github.com/akring/lobe-mygo/mygo1/pkg/motion"
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
)

type MenuItem struct {
	// Key is passed to OnSelect when the item is chosen.
	Key string
	// Label is the item's text.
	Label string
	// Icon shows before the label.
	Icon *ui.SVG
	// Hotkey shows a key combination in a key cap at the end of the row, written as display.Hotkey
	// takes it, as "mod+d"; it does not bind the keys.
	Hotkey string
	// Extra shows text at the end of the row, after the label.
	Extra string
	// Danger colors the item with the error color.
	Danger bool
	// Disabled dims the item and keeps it from being chosen.
	Disabled bool
	// Divider makes the item a line between groups; its other fields are ignored.
	Divider bool
}

type DropdownMenuProps struct {
	// Items are the menu's rows, in order.
	Items []MenuItem
	OnSelect func(string)
}

var menuItemTransition = ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true}

// DropdownMenu opens a menu below a custom trigger.
func DropdownMenu(open *ui.Signal[bool], p DropdownMenuProps, trigger func(ui.Element)) {
	m := ui.MenuBase(open)
	trigger(m.Trigger)
	menuPopup(m, p, 6)
}

// ContextMenu opens at the target's secondary click or keyboard menu request.
func ContextMenu(target ui.Element, p DropdownMenuProps) {
	menuPopup(ui.ContextMenuBase(target, ui.NewSignal(false)), p, 0)
}

func menuPopup(m *ui.MenuParts, p DropdownMenuProps, gap float32) {
	m.Popup(func(panel ui.Element) {
		tk := theme.TokensOf()
		panel.Style(s.MarginTop(gap), s.Padding(4), s.Radius(tk.BorderRadius), s.MinWidth(220),
			s.Background(tk.BgElevated)).Style(motion.Popup().Attrs()...)
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Children(func() {
			for _, it := range p.Items {
				if it.Divider {
					m.Separator().Style(s.Height(1), s.Margin(4, 0), s.AlignSelf(s.Stretch), s.Background(tk.Border))
					continue
				}
				menuItem(tk, m, it).OnClick(func() {
					if p.OnSelect != nil && !it.Disabled {
						p.OnSelect(it.Key)
					}
				})
			}
		})
	})
}

func menuItem(tk *theme.Tokens, m *ui.MenuParts, it MenuItem) ui.Element {
	item := m.Item().Disabled(it.Disabled).Style(s.Padding(6, 12), s.MinHeight(32), s.Radius(tk.BorderRadiusSM), s.AlignSelf(s.Stretch), s.FontSize(14), ui.Animate(&menuItemTransition))
	fg, icon := tk.Text, tk.TextSecondary
	if it.Danger {
		fg, icon = tk.Error, tk.Error
	}
	hover := tk.FillTertiary
	if it.Danger {
		hover = tk.ErrorBg
	}
	if it.Disabled {
		fg, icon = tk.TextDisabled, tk.TextDisabled
		item.Style(s.Opacity(0.5))
	} else {
		item.Style(s.Hover(s.Background(hover)), s.Focused(s.Background(hover)), s.Pressed(s.Background(tk.FillSecondary)))
	}
	item.Style(s.TextColor(fg))
	item.Children(func() {
		ui.Row().Style(s.Grow(1)).Children(func() {
			if it.Icon != nil {
				ui.Icon(it.Icon).Style(s.FontSize(14), s.TextColor(icon), s.Margin(0, 12, 0, 0))
			}
			ui.Text(it.Label).Style(s.Grow(1), s.SingleLine(true))
			if it.Extra != "" {
				ui.Text(it.Extra).Style(s.Font("monospace"), s.FontSize(12), s.TextColor(tk.TextTertiary), s.Padding(0, 0, 0, 16), s.SingleLine(true))
			}
			if it.Hotkey != "" {
				// The cap sits 5 DIPs from the row's top, bottom and end alike, so its glyphs line up
				// with the icon's 12 DIP inset; the negative margins keep it from growing the 32 DIP row.
				display.Hotkey(it.Hotkey, display.HotkeyProps{Compact: true}).Style(s.Margin(-2, -7, -2, 16))
			}
		})
	})
	return item
}
