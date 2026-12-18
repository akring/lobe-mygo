package motion

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func playTime(tt *ui.Tester, moving func() bool) time.Duration {
	const step = 16 * time.Millisecond
	elapsed := step
	for moving() && elapsed < 3*time.Second {
		tt.Frame()
		elapsed += step
	}
	return elapsed
}

func enterExitTimes(t *testing.T, tr Transition) (enter, exit time.Duration) {
	t.Helper()
	var panel ui.Element
	var moving ui.Reader[bool]
	var shown *ui.Signal[bool]
	tt := ui.NewTester(func() {
		shown = ui.NewSignal(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(shown, func() {
				panel = ui.Box().Style(s.Width(120), s.Height(80), s.Background(s.RGB(30, 30, 30))).Style(tr.Attrs()...)
				moving = panel.Transitioning()
			})
		})
	}, 300, 300)
	shown.Set(true)
	tt.Frame()
	enter = playTime(tt, moving.Get)
	shown.Set(false)
	tt.Frame()
	exit = playTime(tt, panel.Valid)
	return enter, exit
}

// The tester's frames land on display refreshes, so the frame that ends an animation comes up to
// one refresh (about 17 ms) after its duration.
func near(got, want time.Duration) bool {
	d := got - want
	return d >= 0 && d <= 25*time.Millisecond
}

func TestPresetEnterAndExitDurations(t *testing.T) {
	cases := []struct {
		name        string
		tr          Transition
		enter, exit time.Duration
	}{
		{"popup", Popup(), 150 * time.Millisecond, 75 * time.Millisecond},
		{"modal", Modal(), 220 * time.Millisecond, 120 * time.Millisecond},
		{"backdrop", Backdrop(), 180 * time.Millisecond, 180 * time.Millisecond},
		{"drawer", Drawer(Right), 300 * time.Millisecond, 220 * time.Millisecond},
		{"collapse", Collapse(), 200 * time.Millisecond, 200 * time.Millisecond},
		{"toast", Toast(Bottom), 400 * time.Millisecond, 400 * time.Millisecond},
	}
	for _, c := range cases {
		enter, exit := enterExitTimes(t, c.tr)
		if !near(enter, c.enter) || !near(exit, c.exit) {
			t.Errorf("%s plays %v in and %v out, want %v and %v", c.name, enter, exit, c.enter, c.exit)
		}
	}
}

func TestTooltipExitsFast(t *testing.T) {
	_, exit := enterExitTimes(t, Tooltip())
	if !near(exit, 100*time.Millisecond) {
		t.Errorf("tooltip exits in %v, want 100ms", exit)
	}
}

func TestDrawerComesFromItsSide(t *testing.T) {
	for _, c := range []struct {
		side   Side
		xp, yp float32
	}{{Right, 100, 0}, {Left, -100, 0}, {Bottom, 0, 100}, {Top, 0, -100}} {
		m := Drawer(c.side).Enter
		if m.XPercent != c.xp || m.YPercent != c.yp || m.Opacity != 1 {
			t.Errorf("Drawer(%v).Enter = %+v", c.side, *m)
		}
	}
}

func TestTowardTurnsTheOffsetToStartAtTheAnchor(t *testing.T) {
	cases := []struct {
		side Side
		x, y float32
	}{{Bottom, 0, -6}, {Top, 0, 6}, {Right, -6, 0}, {Left, 6, 0}}
	for _, c := range cases {
		tr := Toward(Popup(), c.side)
		for name, m := range map[string]*Pose{"enter": tr.Enter, "exit": tr.Exit} {
			if m.X != c.x || m.Y != c.y {
				t.Errorf("side %v %s = (%v, %v), want (%v, %v)", c.side, name, m.X, m.Y, c.x, c.y)
			}
			if m.Scale != 0.96 || !m.Flip {
				t.Errorf("side %v %s lost scale or flip: %+v", c.side, name, m)
			}
		}
	}
	if p := Popup(); p.Enter.Y != -6 {
		t.Errorf("Toward changed the preset it was given: %+v", p.Enter)
	}
}
