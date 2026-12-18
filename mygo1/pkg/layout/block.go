package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/motion"
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
)

type BlockVariant int

const (
	BlockFilled BlockVariant = iota
	BlockOutlined
	BlockBorderless
)

type BlockProps struct {
	// Variant picks the surface: Filled tints it, Outlined puts it on the container color inside a
	// border, Borderless has none.
	Variant BlockVariant
	// Clickable makes the block a button that deepens its surface under the pointer.
	Clickable bool
	// Shadow lifts the block with a soft layered shadow in the border colors.
	Shadow bool
}

var blockTransition = ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true}

// Block is a rounded column on a Lobe UI surface; give it its size and children.
func Block(p BlockProps) ui.Element {
	tk := theme.TokensOf()
	var b ui.Element
	if p.Clickable {
		b = ui.ButtonBase().Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Cursor(s.CursorPointer))
	} else {
		b = ui.Box()
	}
	b.Style(s.Radius(tk.BorderRadius), ui.Animate(&blockTransition))
	hover := s.Background(tk.FillTertiary)
	switch p.Variant {
	case BlockOutlined:
		b.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
		hover = s.BorderColor(tk.Border)
	case BlockFilled:
		b.Style(s.Background(tk.FillTertiary))
		hover = s.Background(tk.FillSecondary)
	}
	if p.Clickable {
		b.Style(s.Hover(hover))
	}
	if p.Shadow {
		b.Style(tk.SurfaceShadow())
	}
	return b
}
