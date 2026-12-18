package theme

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Config is a light and a dark set of tokens that a window applies in place of
// Lobe UI's defaults, such as tokens generated from an app's own brand. Make it
// once with NewConfig and apply it at the top of each view; the components
// inside then draw with its tokens.
type Config struct {
	light, dark           Tokens
	lightTheme, darkTheme *ui.Theme
}

var (
	// configs maps each theme a Config made to the tokens it came from, so
	// TokensOf follows whichever theme the widgets being built take: the
	// window's, or that of a Themed around them.
	configs sync.Map // *ui.Theme -> *Config

	defaults = NewConfig(lightTokens, darkTokens)
)

// NewConfig makes a Config from a light and a dark set of tokens. Their Dark
// fields are set to match. Keep the Config for the life of the app rather than
// making one for each frame: every Config is remembered.
func NewConfig(light, dark Tokens) *Config {
	light.Dark, dark.Dark = false, true
	cfg := &Config{light: light, dark: dark}
	cfg.lightTheme, cfg.darkTheme = cfg.light.Theme(), cfg.dark.Theme()
	configs.Store(cfg.lightTheme, cfg)
	configs.Store(cfg.darkTheme, cfg)
	return cfg
}

// Apply makes the window use the Config's light or dark theme, following the
// system's appearance.
func (cfg *Config) Apply() {
	c := ui.Current()
	c.SetThemes(cfg.lightTheme, cfg.darkTheme)
	c.SetTooltipStyle(s.Of(s.Padding(4, 8), s.Radius(cfg.light.BorderRadiusSM), s.MaxWidth(320),
		s.Background(s.LightDark(cfg.light.BgElevated, cfg.dark.BgElevated)),
		s.TextColor(s.LightDark(cfg.light.TextLabel, cfg.dark.TextLabel)), s.FontSize(cfg.light.FontSizeSM)))
}

// Theme returns the Config's dark or light theme, for a Themed subtree.
func (cfg *Config) Theme(dark bool) *ui.Theme {
	if dark {
		return cfg.darkTheme
	}
	return cfg.lightTheme
}

// Tokens returns a copy of the Config's dark or light tokens.
func (cfg *Config) Tokens(dark bool) *Tokens {
	t := cfg.light
	if dark {
		t = cfg.dark
	}
	return &t
}

// Default returns the Config of Lobe UI's own tokens, which Apply uses.
func Default() *Config { return defaults }

// Apply makes the window use Lobe UI's light or dark theme, following the
// system's appearance.
func Apply() { defaults.Apply() }

// TokensOf returns a copy of the tokens of the theme the widgets being built
// take: those of the Config that made it, or Lobe UI's light or dark tokens
// for any other theme.
func TokensOf() *Tokens {
	return CurrentConfig().Tokens(ui.Current().Theme().Dark)
}

// CurrentConfig returns the brand used by the current subtree.
func CurrentConfig() *Config {
	if cfg, ok := configs.Load(ui.Current().Theme()); ok {
		return cfg.(*Config)
	}
	return defaults
}
