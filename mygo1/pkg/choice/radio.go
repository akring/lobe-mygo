package choice

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/motion"
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
)

var (
	dotIn  = ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}
	dotOut = ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.ExitEase}
)

type RadioProps struct {
	// Size is the circle's diameter in DIPs; 0 is 16.
	Size float32
	// Disabled dims the radio and keeps it from being chosen.
	Disabled bool
}

type RadioGroupProps struct {
	// Vertical stacks the radios; they sit in a wrapping row otherwise.
	Vertical bool
	// Gap is the space between the radios: 12 DIPs when zero.
	Gap float32
}

// Radio shows a radio button choosing value into *selected, with a label. Build radios of one
// choice in a RadioGroup, where the arrows move between them.
func Radio[T comparable](selected *ui.Signal[T], value T, label string, p RadioProps) ui.Element {
	tk := theme.TokensOf()
	size := p.Size
	if size <= 0 {
		size = 16
	}
	row := ui.RadioBase(selected, value).Style(s.Gap(float32(int(size/2))), s.Align(s.Center), s.Cursor(s.CursorPointer))
	if p.Disabled {
		row.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
	}
	checked := func() bool { return selected.Get() == value }
	row.Children(func() {
		circle := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
		styleChoice(row, circle, checked, p.Disabled)
		if p.Disabled {
			circle.Style(s.Opacity(0.25))
		}
		circle.Children(func() {
			ui.Show(checked, func() {
				dot := float32(int(size*0.375 + 0.5))
				ui.Box().Style(s.Width(dot), s.Height(dot), s.Radius(dot/2), s.Background(tk.PrimaryForeground),
					s.Enter(s.Scale(0)), s.Exit(s.Scale(0)), ui.Animate(&ui.Transition{Animation: dotIn, ExitDuration: dotOut.Duration, ExitEase: dotOut.Ease}))
			})
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return row
}

// RadioGroup holds the radios fn builds as one choice: Tab stops at the chosen one and the arrows
// choose among them.
func RadioGroup(p RadioGroupProps, fn func()) ui.Element {
	gap := p.Gap
	if gap == 0 {
		gap = 12
	}
	g := ui.RadioGroup(fn).Style(s.Gap(gap))
	if !p.Vertical {
		g.Style(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center))
	}
	return g
}
