package field

import (
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/motion"
)

type InputVariant int

const (
	InputOutlined InputVariant = iota
	InputFilled
	InputBorderless
)

type InputProps struct {
	// Variant picks the surface: Outlined sits on the container with a border, Filled uses a
	// neutral fill, Borderless has neither.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding, font size and corner radius.
	Size theme.Size
	// Placeholder shows while the input is empty.
	Placeholder string
	// Prefix shows an icon before the text.
	Prefix *ui.SVG
	// Suffix shows an icon after the text.
	Suffix *ui.SVG
	// Invalid draws the error border, and the error ring while focused.
	Invalid bool
}

type TextAreaProps struct {
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Placeholder shows while the text area is empty.
	Placeholder string
	// MinRows is the height in lines when empty; 0 is 2.
	MinRows int
	// MaxRows is how many lines it grows to before it scrolls; 0 is 8.
	MaxRows int
	// Invalid draws the error border, and the error ring while focused.
	Invalid bool
}

var fieldTransition = ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true, Shadow: true}

func Input(value *ui.Signal[string], p InputProps) ui.Element {
	tk := theme.TokensOf()
	root := fieldRow(tk, p.Size).Style(s.Gap(8), s.AlignSelf(s.Stretch))
	var input ui.Element
	root.Children(func() {
		affix(tk, p.Prefix)
		input = ui.TextInputBase(value).
			Placeholder(p.Placeholder).Style(s.Grow(1), s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)

		affix(tk, p.Suffix)
	})
	styleField(root, tk, p.Variant, p.Invalid)
	return input
}

func TextArea(value *ui.Signal[string], p TextAreaProps) ui.Element {
	tk := theme.TokensOf()
	minRows, maxRows := p.MinRows, p.MaxRows
	if minRows <= 0 {
		minRows = 2
	}
	if maxRows <= 0 {
		maxRows = 8
	}
	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Padding(8, 12, 8, 12), s.Radius(tk.BorderRadius), s.FontSize(14), s.TextColor(tk.Text), s.Cursor(s.CursorText)).Style(ui.Animate(&fieldTransition))
	var area ui.Element
	root.Children(func() {
		area = ui.TextAreaBase(value).Lines(minRows, maxRows).
			Placeholder(p.Placeholder).FocusRing(false).
			Style(s.Width(s.Fill), s.PlaceholderColor(tk.TextPlaceholder))
	})
	styleField(root, tk, p.Variant, p.Invalid)
	return area
}

func affix(tk *theme.Tokens, svg *ui.SVG) {
	if svg != nil {
		ui.Icon(svg).Style(s.TextColor(tk.TextTertiary))
	}
}

func styleField(root ui.Element, tk *theme.Tokens, v InputVariant, invalid bool) {
	root.Style(s.BorderWidth(1), s.BorderColor(s.Transparent))
	switch v {
	case InputFilled:
		root.Style(s.Background(tk.FillTertiary), s.Hover(s.Background(tk.FillSecondary)), s.FocusWithin(s.Background(tk.FillTertiary)))
	case InputOutlined:
		root.Style(s.Background(tk.BgContainer), s.BorderColor(tk.BorderSecondary), s.Hover(s.BorderColor(tk.Border)))
	}
	if invalid {
		root.Style(s.BorderColor(tk.Error), s.FocusWithin(s.BorderColor(tk.Error), s.Shadow(s.BoxShadow{Spread: 2, Color: tk.ErrorBg})))
	} else if v == InputOutlined {
		root.Style(s.FocusWithin(s.BorderColor(tk.Primary), s.Shadow(s.BoxShadow{Spread: 2, Color: tk.PrimaryBg})))
	}
}

func fieldRow(tk *theme.Tokens, size theme.Size) ui.Element {
	return styleFieldRow(ui.Row(), tk, size)
}

func styleFieldRow(e ui.Element, tk *theme.Tokens, size theme.Size) ui.Element {
	minHeight, fontSize, radius, padding := float32(32), float32(14), tk.BorderRadius, float32(12)
	switch size {
	case theme.Small:
		minHeight, fontSize, radius, padding = 24, 12, tk.BorderRadiusSM, 8
	case theme.Large:
		minHeight, fontSize, radius = 40, 16, tk.BorderRadiusLG
	}
	return e.Style(s.MinHeight(minHeight), s.PaddingX(padding), s.Radius(radius), s.Align(s.Center),
		s.FontSize(fontSize), s.TextColor(tk.Text), s.Cursor(s.CursorText), ui.Animate(&fieldTransition))
}
