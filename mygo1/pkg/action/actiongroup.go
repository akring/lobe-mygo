package action

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/akring/lobe-mygo/mygo1/pkg/overlay"
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
)

type ActionGroupItem struct {
	// Key is passed to OnSelect when the icon is clicked.
	Key string
	// Icon is the button's glyph; Label names it and shows as its tooltip.
	Icon  *ui.SVG
	Label string
	// Danger colors the glyph with the error color.
	Danger bool
	// Disabled keeps the icon from being clicked.
	Disabled bool
}

type ActionIconGroupVariant int

const (
	GroupFilled ActionIconGroupVariant = iota
	GroupOutlined
	GroupBorderless
)

type ActionIconGroupProps struct {
	// Items are the icons, in order.
	Items []ActionGroupItem
	OnSelect func(string)
	// Menu, if set, adds a More icon at the end that opens a menu of these items.
	Menu []overlay.MenuItem
	// Variant picks the group's surface: Filled tints it, Outlined borders it on the container
	// color, Borderless shows a fill only under the pointer.
	Variant ActionIconGroupVariant
	// Size sets the icons' size, as ActionIcon's.
	Size theme.Size
	// Vertical stacks the icons in a column.
	Vertical bool
	// Disabled dims the group and keeps its icons and menu from being used.
	Disabled bool
	// Shadow lifts the group with a soft layered shadow in the border colors.
	Shadow bool
}

// ActionIconGroup shows a row of icon buttons on one surface, as the actions under a message, with
// an optional More menu.
func ActionIconGroup(p ActionIconGroupProps) ui.Element {
	tk := theme.TokensOf()
	layout := ui.Row
	if p.Vertical {
		layout = ui.Column
	}
	root := layout().Style(s.Padding(2), s.Radius(tk.BorderRadius), s.Align(s.Center), s.AlignSelf(s.Start), ui.Animate(&buttonTransition))
	switch p.Variant {
	case GroupOutlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
	case GroupBorderless:
		root.Style(s.Hover(s.Background(tk.FillTertiary)))
	default:
		root.Style(s.Background(tk.FillTertiary))
	}
	if p.Disabled {
		root.Style(s.Opacity(0.5), s.Cursor(s.CursorNotAllowed))
	}
	if p.Shadow {
		root.Style(tk.SurfaceShadow())
	}
	root.Children(func() {
		for _, it := range p.Items {
			ip := ActionIconProps{Size: p.Size, Danger: it.Danger, Title: it.Label}
			ActionIcon(it.Icon, ip).Disabled(p.Disabled || it.Disabled).OnClick(func() {
				if p.OnSelect != nil {
					p.OnSelect(it.Key)
				}
			})
		}
		if len(p.Menu) > 0 {
			open := ui.NewSignal(false)
			overlay.DropdownMenu(open, overlay.DropdownMenuProps{Items: p.Menu, OnSelect: p.OnSelect}, func(t ui.Element) {
				StyleActionIcon(t.Disabled(p.Disabled), lucide.Ellipsis(), ActionIconProps{Size: p.Size, Title: l10n.Text("more")})
			})
		}
	})
	return root
}
