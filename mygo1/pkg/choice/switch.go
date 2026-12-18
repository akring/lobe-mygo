package choice

import (
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/motion"
)

type SwitchProps struct {
	// Size is theme.Middle (36 by 22 DIPs) or theme.Small (28 by 16).
	Size theme.Size
}

type switchMetrics struct {
	w, h, thumb, checkedX, pressedCheckedX, pressedWidth float32
}

var switchTransition = ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}, Colors: true, Shadow: true}

func Switch(on *ui.Signal[bool], p SwitchProps) ui.Element {
	tk := theme.TokensOf()
	m := switchMetrics{36, 22, 18, 14, 10, 22}
	if p.Size == theme.Small {
		m = switchMetrics{28, 16, 12, 12, 8, 16}
	}

	track := ui.SwitchBase(on).Style(s.Width(m.w), s.Height(m.h), s.Padding(2), s.Radius(100), s.Cursor(s.CursorPointer)).Style(ui.Animate(&switchTransition))
	pressed, hover := ui.NewSignal(false), ui.NewSignal(false)
	track.OnPress(pressed.Set).OnHover(hover.Set)
	track.Style(s.Background(func() s.Color {
		t := theme.TokensOf()
		switch {
		case on.Get() && hover.Get():
			return t.PrimaryHover
		case on.Get():
			return t.Primary
		case hover.Get():
			return t.Fill
		}
		return t.FillSecondary
	}), s.Shadow(s.BoxShadow{Inset:true, Y:1.5, Blur:2, Color:s.RGBA(0,0,0,0.08)}),
		s.Checked(s.Shadow(s.BoxShadow{Inset:true, Y:1.5, Blur:3, Color:s.RGBA(0,0,0,0.18)})))
	track.Children(func() {
		thumb := ui.Box().Style(s.Height(m.thumb), s.Radius(m.thumb/2), s.Background(tk.BgContainer), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.04)}, s.BoxShadow{X: 0, Y: 1, Blur: 1, Spread: 0, Color: s.RGBA(0, 0, 0, 0.06)}, s.BoxShadow{X: 0, Y: 3, Blur: 8, Spread: 0, Color: s.RGBA(0, 30, 80, 0.16)}))
		thumb.Style(s.Width(func() float32 {
			if pressed.Get() { return m.pressedWidth }
			return m.thumb
		}), s.X(func() float32 {
			if !on.Get() { return 0 }
			if pressed.Get() { return m.pressedCheckedX }
			return m.checkedX
		}), ui.Animate(&ui.Transition{Animation: motion.SwitchThumb, Width:true, Pose:true}))
	})
	return track
}
