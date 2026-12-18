package action

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/akring/lobe-mygo/mygo1/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/akring/lobe-mygo/mygo1/pkg/theme"
)

type CopyButtonProps struct {
	// Variant picks the surface, as ActionIcon's.
	Variant ActionIconVariant
	// Size sets the button and icon size, as ActionIcon's.
	Size theme.Size
	// Icon replaces the copy icon.
	Icon *ui.SVG
}

const copiedFor = 2 * time.Second

// CopyButton copies content to the clipboard when clicked, and shows a check and says "Copied"
// for two seconds after.
func CopyButton(content string, p CopyButtonProps) ui.Element {
	c := ui.Current()
	copied := ui.NewSignal(false)
	if p.Icon == nil {
		p.Icon = lucide.Copy()
	}
	b := styleIcon(ui.ButtonBase(), ActionIconProps{Variant: p.Variant, Size: p.Size}, func() *ui.SVG {
		if copied.Get() {
			return lucide.Check()
		}
		return p.Icon
	})
	title := func() string {
		if copied.Get() {
			return l10n.Text("copied")
		}
		return l10n.Text("copy")
	}
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	return b.Label(title).Tooltip(title).OnClick(func() {
		c.WriteClipboard(content)
		cancel()
		copied.Set(true)
		cancel = c.After(copiedFor, func() { copied.Set(false) })
	})
}
