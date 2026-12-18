package choice

import (
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CheckboxShape int

const (
	CheckboxSquare CheckboxShape = iota
	CheckboxCircle
)

type CheckboxProps struct {
	// Indeterminate shows a dash instead of a check, for a box over a partly checked group.
	Indeterminate bool
	// Shape rounds the box: CheckboxSquare has 4 DIP corners, CheckboxCircle is round.
	Shape CheckboxShape
	// Size is the box's side in DIPs; 0 is 16.
	Size float32
}

var (
	checkGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	dashGlyph  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))

	checkboxTransition = ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.215, 0.61, 0.355, 1)}, Colors: true}
)

func Checkbox(checked *ui.Signal[bool], label string, p CheckboxProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 16
	}

	var row ui.Element
	mixed := ui.NewSignal(p.Indeterminate)
	if p.Indeterminate {
		state := ui.NewSignal(ui.CheckMixed)
		row = ui.CheckboxStateBase(state)
		ui.Watch(state.Get, func(v, _ ui.CheckState) {
			if v != ui.CheckMixed {
				mixed.Set(false)
				checked.Set(v == ui.CheckOn)
			}
		})
		ui.Watch(checked.Get, func(on, _ bool) {
			if !mixed.Peek() {
				if on { state.Set(ui.CheckOn) } else { state.Set(ui.CheckOff) }
			}
		})
	} else {
		row = ui.CheckboxBase(checked)
	}
	row.Style(s.Gap(8), s.Cursor(s.CursorPointer))
	filled := func() bool { return mixed.Get() || checked.Get() }
	radius := float32(4)
	glyphScale := float32(0.75)
	if p.Shape == CheckboxCircle {
		radius, glyphScale = size/2, 0.66
	}

	row.Children(func() {
		box := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(radius), s.BorderWidth(1), s.TextColor(s.Palette.AccentText), s.Align(s.Center), s.Justify(s.Center))
		styleChoice(row, box, filled, false)
		box.Children(func() {
			ui.Show(mixed, func() {
				ui.Icon(dashGlyph).Style(s.FontSize(size * glyphScale))
			}, func() {
				ui.Show(checked, func() { ui.Icon(checkGlyph).Style(s.FontSize(size * glyphScale)) })
			})
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return row
}

func styleChoice(row, box ui.Element, filled func() bool, disabled bool) {
	hover := ui.NewSignal(false)
	row.OnHover(hover.Set)
	box.Style(ui.Animate(&checkboxTransition), s.BorderColor(func() s.Color {
		tk := theme.TokensOf()
		switch {
		case disabled:
			return tk.Fill
		case filled():
			return tk.Primary
		case hover.Get():
			return tk.Border
		}
		return tk.BorderSecondary
	}), s.Background(func() s.Color {
		tk := theme.TokensOf()
		if disabled {
			return tk.Fill
		}
		if filled() {
			return tk.Primary
		}
		return tk.BgContainer
	}))
}
