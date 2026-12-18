package action

import (
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/motion"
)

type SegmentedVariant int

const (
	SegmentedFilled SegmentedVariant = iota
	SegmentedOutlined
)

type SegmentedProps struct {
	// Variant picks the track: Filled sits on the layout color with a faint border, Outlined
	// has only a border.
	Variant SegmentedVariant
	// Size sets the item height (26, 32 or 36), padding and font size.
	Size theme.Size
	// Block stretches the track across its parent and shares the width between the items.
	Block bool
}

type segmentedMatch struct{ selected *ui.Signal[int] }

var segmentPress = ui.Animation{Duration: 120 * time.Millisecond, Ease: motion.EaseOut}

func Segmented(selected *ui.Signal[int], options []string, p SegmentedProps) ui.Element {
	tk := theme.TokensOf()
	height, padding, fontSize := float32(32), float32(12), float32(13)
	switch p.Size {
	case theme.Small:
		height, padding, fontSize = 26, 10, 12
	case theme.Large:
		height, padding, fontSize = 36, 16, 14
	}

	cfg := theme.CurrentConfig()
	l, d := cfg.Tokens(false), cfg.Tokens(true)
	indicator := s.LightDark(l.BgElevated, d.BgElevated)
	parts := ui.SegmentedBase(selected)
	track := parts.Group.Style(s.Padding(3), s.Gap(4), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1))
	if p.Variant == SegmentedOutlined {
		track.Style(s.BorderColor(s.LightDark(l.BorderSecondary, d.BorderSecondary)))
		indicator = s.LightDark(l.FillSecondary, d.FillSecondary)
	} else {
		track.Style(s.Background(s.LightDark(l.BgLayout, d.BgLayout)), s.BorderColor(s.LightDark(l.FillQuaternary, d.FillQuaternary)))
	}
	if p.Block {
		track.Style(s.AlignSelf(s.Stretch))
	}

	slide := &ui.Transition{Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: motion.EaseOut}, Position: true, Size: true, Match: segmentedMatch{selected}}

	track.Children(func() {
		for i, option := range options {
			seg := parts.Segment().Style(s.Height(height), s.PaddingX(padding), s.Radius(tk.BorderRadius),
				s.FontSize(fontSize), s.FontWeight(500), s.Cursor(s.CursorPointer),
				s.TextColor(s.LightDark(l.TextSecondary, d.TextSecondary)), s.Checked(s.TextColor(s.Palette.Text)),
				s.Hover(s.TextColor(s.Palette.Text)), s.Pressed(s.Scale(0.98)),
				ui.Animate(&ui.Transition{Animation: segmentPress, Pose: true}))
			if p.Block {
				seg.Style(s.Grow(1), s.Basis(0))
			}
			seg.Children(func() {
				ui.Show(func() bool { return selected.Get() == i }, func() {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(tk.BorderRadius), s.Background(indicator), s.ZIndex(-1), ui.Animate(slide))
				})
				ui.Text(option).Style(s.SingleLine(true))
			})
		}
	})
	return track
}
