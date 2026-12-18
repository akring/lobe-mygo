package field

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/display"
	"github.com/akring/lobe-mygo/mygo1/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
)

type SearchBarProps struct {
	// Placeholder shows while the query is empty: "Type keywords..." when empty.
	Placeholder string
	// ShortKey, written as display.Hotkey takes it ("mod+k"), focuses the search from anywhere in
	// the window, and shows as a tag at the end while the search is empty and not focused.
	ShortKey string
	// Platform names the ShortKey's keys and picks what mod means, as display.HotkeyProps's.
	Platform display.HotkeyPlatform
	// Loading spins a loader in place of the search icon.
	Loading bool
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
	// OnSearch runs with the query when Enter is pressed.
	OnSearch func(query string)
}

// SearchBar is an Input for a search query: a search icon before it, a button clearing the query,
// and an optional window-wide shortcut that focuses it. It returns the text input.
func SearchBar(query *ui.Signal[string], p SearchBarProps) ui.Element {
	tk := theme.TokensOf()
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = l10n.Text("searchPlaceholder")
	}

	root := fieldRow(tk, p.Size).Style(s.Gap(4), s.AlignSelf(s.Stretch))
	var input ui.Element
	root.Children(func() {
		svg := lucide.Search()
		if p.Loading {
			svg = lucide.LoaderCircle()
		}
		icon := ui.Icon(svg).Style(s.TextColor(tk.TextPlaceholder), s.NoShrink(true), s.MarginRight(4))
		if p.Loading {
			spin := ui.Loop(time.Second, ui.Linear)
			icon.Style(s.Rotate(func() float32 { return spin.Get() * 360 }))
		}
		editor := ui.TextInputBase(query)
		input = editor.Placeholder(placeholder).Style(s.Grow(1), s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)
		focused := ui.NewSignal(false)
		input.OnFocus(focused.Set)
		if mods, key, ok := display.HotkeyBinding(p.ShortKey, p.Platform); ok {
			ui.Shortcut(mods, key, func() { input.Focus() })
			input.KeyShortcuts(mods, key)
		}
		if p.OnSearch != nil {
			editor.OnSubmit(func() { p.OnSearch(query.Peek()) })
		}
		ui.Show(func() bool { return query.Get() != "" }, func() {
			clear := ui.ButtonBase().Label(l10n.Text("clear")).Style(s.Width(16), s.Height(16), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), s.TextColor(tk.TextTertiary))
			clear.Style(s.Hover(s.TextColor(tk.TextSecondary)))
			clear.OnClick(func() {
				query.Set("")
				input.Focus()
			})
			clear.Children(func() { ui.Icon(lucide.CircleX()).Style(s.FontSize(14)) })
		}, func() {
			ui.Show(func() bool { return p.ShortKey != "" && !focused.Get() }, func() {
				display.Hotkey(p.ShortKey, display.HotkeyProps{Compact: true, Size: p.Size, Platform: p.Platform}).Style(s.TextColor(tk.TextDescription))
			})
		})
	})
	styleField(root, tk, p.Variant, false)
	return input
}
