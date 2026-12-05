package app

import (
	"mytiez/internal/theme"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	panelWidth        = 400
	panelHeight       = 480
	minPanelWidth     = 320
	minPanelHeight    = 300
	panelCornerRadius = 12

	radiusPill = theme.RadiusPill
)

var (
	myTiezLightTheme = theme.LightDefault
	myTiezDarkTheme  = theme.DarkDefault

	shadowAlpha    = theme.ShadowAlpha
	surfaceBg      = theme.SurfaceBg
	themeSourceFor = theme.ThemeSourceFor
	applyAccentColor = theme.ApplyAccent
)

var applyThemeSourceFn = func(source mygo.ThemeSource) {
	if mygo.App.IsReady() {
		mygo.Theme.SetSource(source)
	}
}

func (a *clipApp) activePreset() theme.Preset {
	return theme.ByID(a.settings.Theme)
}

func (a *clipApp) themeMetrics() theme.Metrics {
	m := a.activePreset().Metrics
	if a.settings.CardRadius > 0 {
		m.RadiusCard = min(a.settings.CardRadius, 32)
	}
	return m
}

func (a *clipApp) themeMotion() theme.Motion {
	return a.activePreset().Motion
}

func (a *clipApp) themeCardActions() theme.CardActionStyle {
	return a.activePreset().CardActions
}

func (a *clipApp) themeSwitch() theme.SwitchStyle {
	return a.activePreset().Switch
}

func (a *clipApp) themeScrollTop() theme.ScrollTopStyle {
	return a.activePreset().ScrollTop
}

func (a *clipApp) themeOrderBadge() theme.OrderBadgeStyle {
	return a.activePreset().OrderBadge
}

func (a *clipApp) activeThemeBase(dark bool) *ui.Theme {
	return a.activePreset().ThemeFor(dark)
}

func (a *clipApp) usingVibrancy(c *ui.Context) bool {
	return c.Vibrancy() && a.activePreset().UsesVibrancy()
}

func (a *clipApp) rootBackground(c *ui.Context, t *ui.Theme) ui.Color {
	return theme.RootBackground(a.settings.Theme, t, a.usingVibrancy(c))
}

func (a *clipApp) floatingSurface(c *ui.Context, t *ui.Theme) ui.Color {
	return theme.FloatingSurface(a.settings.Theme, t, a.usingVibrancy(c))
}

func (a *clipApp) attachTooltip(c *ui.Context, anchor ui.Element, tip string) {
	if tip == "" {
		return
	}
	ui.TooltipBase(c, anchor, func(el ui.Element) {
		t := c.Theme()
		bg, border := theme.TooltipColors(a.settings.Theme, t)
		el.Padding(5, 10).Radius(max(float32(0), a.themeMetrics().RadiusGroup-2)).MaxWidth(240).
			Background(bg).
			Border(1, border).
			Shadow(0, 4, 14, 0, ui.RGBA(0, 0, 0, shadowAlpha(t, 0.08, 0.30))).
			Children(func() {
				ui.Text(c, tip).FontSize(13).FontWeight(500).TextColor(t.Text).Wrap()
			})
	})
}

func (a *clipApp) attachTruncatedTooltip(c *ui.Context, anchor ui.Element, tip string) {
	if tip != "" && anchor.Truncated() {
		a.attachTooltip(c, anchor, tip)
	}
}

func (a *clipApp) applyColorMode() {
	applyThemeSourceFn(themeSourceFor(a.settings.ColorMode))
	a.invalidateStickers()
}

func (a *clipApp) applyBackdrop() {
	if a.panel == nil {
		return
	}
	a.panel.SetVibrancy(a.activePreset().Vibrancy())
}

func autoUIScaleForWorkArea(goos string, workArea mygo.Rectangle) float32 {
	if goos == "darwin" {
		if workArea.Height > 0 && workArea.Height < 700 {
			return 0.85
		}
		return 0.88
	}
	if (workArea.Height > 0 && workArea.Height < 760) || (workArea.Width > 0 && workArea.Width < 1100) {
		return 0.90
	}
	return 1.0
}

func (a *clipApp) refreshAutoUIScaleForWorkArea(workArea mygo.Rectangle) {
	next := autoUIScaleForWorkArea(currentOS, workArea)
	if a.uiScale.autoScale == next {
		return
	}
	a.uiScale.autoScale = next
	if a.panel != nil && a.settings.UIScale <= 0 {
		a.panel.Invalidate()
	}
}

func (a *clipApp) refreshAutoUIScale() {
	if a.panel == nil || !mygo.App.IsReady() {
		return
	}
	a.refreshAutoUIScaleForWorkArea(panelDisplay(a.panel).WorkArea)
}

func (a *clipApp) effectiveUIScale(c *ui.Context) float32 {
	if a.settings.UIScale > 0 {
		return max(0.70, min(a.settings.UIScale, 1.30))
	}
	if a.uiScale.autoScale > 0 {
		return a.uiScale.autoScale
	}
	if a.panel != nil && mygo.App.IsReady() {
		a.uiScale.autoScale = autoUIScaleForWorkArea(currentOS, panelDisplay(a.panel).WorkArea)
		return a.uiScale.autoScale
	}
	return 1.0
}

func (a *clipApp) resolveTheme(c *ui.Context) *ui.Theme {
	return theme.Resolve(theme.ResolveOptions{
		ThemeID:         a.settings.Theme,
		ColorMode:       a.settings.ColorMode,
		AccentColor:     a.settings.AccentColor,
		BackgroundColor: a.settings.BackgroundColor,
		SurfaceColor:    a.settings.SurfaceColor,
		SurfaceOpacity:  a.settings.SurfaceOpacity,
		BorderColor:     a.settings.BorderColor,
		TextColor:       a.settings.TextColor,
		FontFamily:      a.settings.FontFamily,
		SystemDark:      c.Theme().Dark,
		Vibrancy:        c.Vibrancy(),
		TextScale:       c.Preferences().TextScale,
	})
}
