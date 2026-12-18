package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Pose struct {
	X, Y, XPercent, YPercent float32
	Scale, Opacity           float32
	Flip, Collapse           bool
}

func (p Pose) attrs() []s.Attr {
	attrs := []s.Attr{s.Opacity(p.Opacity), s.X(p.X), s.Y(p.Y), s.TranslatePercent(p.XPercent, p.YPercent)}
	if p.Scale != 0 {
		attrs = append(attrs, s.Scale(p.Scale))
	}
	if p.Collapse {
		attrs = append(attrs, s.Height(0))
	}
	return attrs
}

type Transition struct {
	Duration, ExitDuration time.Duration
	Ease, ExitEase         ui.Easing
	Animation              *ui.Animation
	Enter, Exit            *Pose
}

func (t Transition) Attrs() []s.Attr {
	a := ui.Animation{Duration: t.Duration, Ease: t.Ease}
	if t.Animation != nil {
		a = *t.Animation
	}
	tr := &ui.Transition{Animation: a, ExitDuration: t.ExitDuration, ExitEase: t.ExitEase, Opacity: true, Pose: true}
	attrs := []s.Attr{ui.Animate(tr)}
	if t.Enter != nil {
		tr.Flip, tr.Height = t.Enter.Flip, t.Enter.Collapse
		attrs = append(attrs, s.Enter(t.Enter.attrs()...))
	}
	if t.Exit != nil {
		tr.Flip, tr.Height = tr.Flip || t.Exit.Flip, tr.Height || t.Exit.Collapse
		attrs = append(attrs, s.Exit(t.Exit.attrs()...))
	}
	return attrs
}

type Side int

const (
	Bottom Side = iota
	Top
	Left
	Right
)

func Popup() Transition {
	return Transition{
		Duration:     150 * time.Millisecond,
		Ease:         EaseOut,
		ExitDuration: 75 * time.Millisecond,
		ExitEase:     CSSEaseIn,
		Enter:        &Pose{Scale: 0.96, Y: -6, Flip: true},
		Exit:         &Pose{Scale: 0.96, Y: -6, Flip: true},
	}
}

func Tooltip() Transition {
	enter := Bouncy(280 * time.Millisecond)
	return Transition{
		Animation:    &enter,
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     ExitEase,
		Enter:        &Pose{Scale: 0.97, Y: -3, Flip: true},
		Exit:         &Pose{Scale: 0.97, Y: -3, Flip: true},
	}
}

func Modal() Transition {
	return Transition{
		Duration:     220 * time.Millisecond,
		Ease:         SoftEase,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ExitEase,
		Enter:        &Pose{Scale: 0.97},
		Exit:         &Pose{Scale: 0.98},
	}
}

func Backdrop() Transition {
	return Transition{
		Duration: 180 * time.Millisecond,
		Ease:     SoftEase,
		Enter:    &Pose{},
		Exit:     &Pose{},
	}
}

func Drawer(from Side) Transition {
	offscreen := func() *Pose {
		m := &Pose{Opacity: 1}
		switch from {
		case Right:
			m.XPercent = 100
		case Left:
			m.XPercent = -100
		case Top:
			m.YPercent = -100
		default:
			m.YPercent = 100
		}
		return m
	}
	return Transition{
		Duration:     300 * time.Millisecond,
		Ease:         SoftEase,
		ExitDuration: 220 * time.Millisecond,
		ExitEase:     ExitEase,
		Enter:        offscreen(),
		Exit:         offscreen(),
	}
}

func Toast(from Side) Transition {
	offset := float32(150)
	if from == Top {
		offset = -150
	}
	return Transition{
		Duration: 400 * time.Millisecond,
		Ease:     ToastEase,
		Enter:    &Pose{YPercent: offset},
		Exit:     &Pose{YPercent: offset},
	}
}

func Collapse() Transition {
	return Transition{
		Duration: 200 * time.Millisecond,
		Ease:     EaseOut,
		Enter:    &Pose{Collapse: true, Y: 6},
		Exit:     &Pose{Collapse: true, Y: -6},
	}
}

// Toward turns the offset of a preset made for an element below its anchor, as Popup and Tooltip
// are, so that it starts at the anchor from side.
func Toward(tr Transition, side Side) Transition {
	turn := func(m *Pose) *Pose {
		if m == nil {
			return nil
		}
		t := *m
		switch side {
		case Top:
			t.Y = -m.Y
		case Right:
			t.X, t.Y = m.Y, 0
		case Left:
			t.X, t.Y = -m.Y, 0
		}
		return &t
	}
	tr.Enter, tr.Exit = turn(tr.Enter), turn(tr.Exit)
	return tr
}
