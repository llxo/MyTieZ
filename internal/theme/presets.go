package theme

import (
	"runtime"
	"strings"

	"mytiez/internal/store"
	"mytiez/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func defaultThemeFontForOS(goos string) string {
	if goos == "windows" {
		return "Microsoft YaHei UI"
	}
	return ""
}

func defaultTerminalFontForOS(goos string) string {
	if goos == "darwin" {
		return "Menlo"
	}
	return "Consolas"
}

type palette struct {
	bg             string
	surface        string
	surfaceHover   string
	surfacePressed string
	border         string
	text           string
	textMuted      string
	accent         string
	accentHover    string
	accentPressed  string
	accentText     string
	danger         string
}

var (
	// LightDefault is the default light color theme for MyTieZ.
	LightDefault = buildDefaultTheme(false)
	// DarkDefault is the default dark color theme for MyTieZ.
	DarkDefault = buildDefaultTheme(true)
)

func buildDefaultTheme(dark bool) *ui.Theme {
	if dark {
		t := ui.DarkTheme()
		t.Background = ui.Hex("#181818")
		t.Surface = ui.Hex("#242424")
		t.SurfaceHover = ui.Hex("#2e2e2e")
		t.SurfacePressed = ui.Hex("#383838")
		t.Border = ui.Hex("#444444")
		t.Text = ui.Hex("#eeeeee")
		t.TextMuted = ui.Hex("#adadad")
		ApplyAccent(t, ui.Hex("#10b981"), true)
		t.Danger = ui.Hex("#f87171")
		t.Radius = DefaultMetrics.RadiusControl
		t.Spacing = 4.8
		t.FontSize = 13.5
		if f := defaultThemeFontForOS(runtime.GOOS); f != "" {
			t.Font = f
		}
		ApplyScrollbar(t, DefaultScrollbarStyle)
		return t
	}
	t := ui.LightTheme()
	t.Background = ui.Hex("#f4f6f9")
	t.Surface = ui.Hex("#ffffff")
	t.SurfaceHover = ui.Hex("#f8fafc")
	t.SurfacePressed = ui.Hex("#eef2f6")
	t.Border = ui.Hex("#e4e7ec")
	t.Text = ui.Hex("#182235")
	t.TextMuted = ui.Hex("#5d6676")
	ApplyAccent(t, ui.Hex("#10b981"), false)
	t.Danger = ui.Hex("#c42b1c")
	t.Radius = DefaultMetrics.RadiusControl
	t.Spacing = 4.8
	t.FontSize = 13.5
	if f := defaultThemeFontForOS(runtime.GOOS); f != "" {
		t.Font = f
	}
	ApplyScrollbar(t, DefaultScrollbarStyle)
	return t
}

func cloneThemeWithStyle(base *ui.Theme, radius float32, sb ScrollbarStyle) *ui.Theme {
	cloned := *base
	cloned.Radius = radius
	ApplyScrollbar(&cloned, sb)
	return &cloned
}

func buildThemeFromPalette(dark bool, p palette, m Metrics, font string) *ui.Theme {
	var t *ui.Theme
	if dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Dark = dark
	t.Background = ui.Hex(p.bg)
	t.Surface = ui.Hex(p.surface)
	t.SurfaceHover = ui.Hex(p.surfaceHover)
	t.SurfacePressed = ui.Hex(p.surfacePressed)
	t.Border = ui.Hex(p.border)
	t.Text = ui.Hex(p.text)
	t.TextMuted = ui.Hex(p.textMuted)
	t.Danger = ui.Hex(p.danger)
	if p.accentHover != "" && p.accentPressed != "" && p.accentText != "" {
		t.Accent = ui.Hex(p.accent)
		t.AccentHover = ui.Hex(p.accentHover)
		t.AccentPressed = ui.Hex(p.accentPressed)
		t.AccentText = ui.Hex(p.accentText)
		t.InactiveAccent = t.Accent
	} else {
		ApplyAccent(t, ui.Hex(p.accent), dark)
	}
	t.Radius = m.RadiusControl
	t.Spacing = 4.8
	t.FontSize = 13.5
	if font != "" {
		t.Font = font
	} else if f := defaultThemeFontForOS(runtime.GOOS); f != "" {
		t.Font = f
	}
	return t
}

type presetSpec struct {
	id             string
	light          palette
	dark           palette
	metrics        Metrics
	motion         Motion
	cardActions    CardActionStyle
	scrollbar      ScrollbarStyle
	switchStyle    SwitchStyle
	scrollTop      ScrollTopStyle
	orderBadge     OrderBadgeStyle
	tags           TagStyle
	effects        Effects
	surfaceOpacity float32
	font           string
	name           func(locales.Messages) string
	keywords       string
}

func makePreset(spec presetSpec) Preset {
	light := buildThemeFromPalette(false, spec.light, spec.metrics, spec.font)
	dark := buildThemeFromPalette(true, spec.dark, spec.metrics, spec.font)
	if spec.surfaceOpacity > 0 {
		ApplySurfaceOpacity(light, spec.surfaceOpacity)
		ApplySurfaceOpacity(dark, spec.surfaceOpacity)
	}
	ApplyScrollbar(light, spec.scrollbar)
	ApplyScrollbar(dark, spec.scrollbar)
	return Preset{
		ID:             spec.id,
		Light:          light,
		Dark:           dark,
		Metrics:        spec.metrics,
		Motion:         spec.motion,
		CardActions:    spec.cardActions,
		Scrollbar:      spec.scrollbar,
		Switch:         spec.switchStyle,
		ScrollTop:      spec.scrollTop,
		OrderBadge:     spec.orderBadge,
		Tags:           spec.tags,
		Effects:        spec.effects,
		SurfaceOpacity: spec.surfaceOpacity,
		Font:           spec.font,
		Name:           spec.name,
		Keywords:       spec.keywords,
	}
}

var (
	micaBackdrop = BackdropPreset{
		Vibrancy:          mygo.VibrancyMica,
		IsMica:            true,
		RootOverlayDark:   0,
		RootOverlayLight:  0,
		SurfaceDark:       0.06,
		SurfaceLight:      0.70,
		SurfaceHoverDark:  0.095,
		SurfaceHoverLight: 0.86,
		SurfacePressDark:  0.13,
		SurfacePressLight: 0.94,
		BorderDark:        0.11,
		BorderLight:       0.06,
	}
	acrylicBackdrop = BackdropPreset{
		Vibrancy:          mygo.VibrancyAcrylic,
		IsMica:            false,
		RootOverlayDark:   0.36,
		RootOverlayLight:  0.58,
		SurfaceDark:       0.085,
		SurfaceLight:      0.78,
		SurfaceHoverDark:  0.125,
		SurfaceHoverLight: 0.90,
		SurfacePressDark:  0.165,
		SurfacePressLight: 0.95,
		BorderDark:        0.12,
		BorderLight:       0.06,
	}

	micaMetrics = Metrics{
		RadiusCard: 16, RadiusControl: 12, RadiusGroup: 10, RadiusMicro: 6,
		HeaderBtnSize: 32, HeaderBtnRadius: 8,
		SearchBoxHeight: 44, FilterPillHeight: 28, PillHeight: 30, CardActionSize: 22,
		CardPadTop: 10, CardPadX: 12, CardPadBottom: 11,
		PillControls: false,
	}
	acrylicMetrics = Metrics{
		RadiusCard: 20, RadiusControl: 14, RadiusGroup: 12, RadiusMicro: 7,
		HeaderBtnSize: 32, HeaderBtnRadius: 10,
		SearchBoxHeight: 44, FilterPillHeight: 28, PillHeight: 30, CardActionSize: 22,
		CardPadTop: 10, CardPadX: 13, CardPadBottom: 11,
		PillControls: false,
	}
	sakuraMetrics = Metrics{
		RadiusCard: 22, RadiusControl: 18, RadiusGroup: 15, RadiusMicro: 10,
		HeaderBtnSize: 34, HeaderBtnRadius: 17,
		SearchBoxHeight: 46, FilterPillHeight: 30, PillHeight: 32, CardActionSize: 23,
		CardPadTop: 11, CardPadX: 14, CardPadBottom: 12,
		PillControls: true,
	}
	walnutMetrics = Metrics{
		RadiusCard: 10, RadiusControl: 8, RadiusGroup: 7, RadiusMicro: 5,
		HeaderBtnSize: 31, HeaderBtnRadius: 7,
		SearchBoxHeight: 42, FilterPillHeight: 27, PillHeight: 29, CardActionSize: 22,
		CardPadTop: 10, CardPadX: 12, CardPadBottom: 10,
		PillControls: false,
	}
	cyberpunkMetrics = Metrics{
		RadiusCard: 8, RadiusControl: 6, RadiusGroup: 5, RadiusMicro: 3,
		HeaderBtnSize: 31, HeaderBtnRadius: 5,
		SearchBoxHeight: 42, FilterPillHeight: 27, PillHeight: 29, CardActionSize: 22,
		CardPadTop: 9, CardPadX: 12, CardPadBottom: 10,
		PillControls: false,
	}
	goldMetrics = Metrics{
		RadiusCard: 14, RadiusControl: 10, RadiusGroup: 8, RadiusMicro: 5,
		HeaderBtnSize: 32, HeaderBtnRadius: 16,
		SearchBoxHeight: 44, FilterPillHeight: 28, PillHeight: 30, CardActionSize: 22,
		CardPadTop: 10, CardPadX: 13, CardPadBottom: 11,
		PillControls: false,
	}
	monoMetrics = Metrics{
		RadiusCard: 10, RadiusControl: 8, RadiusGroup: 6, RadiusMicro: 4,
		HeaderBtnSize: 31, HeaderBtnRadius: 6,
		SearchBoxHeight: 42, FilterPillHeight: 27, PillHeight: 29, CardActionSize: 22,
		CardPadTop: 10, CardPadX: 12, CardPadBottom: 10,
		PillControls: false,
	}
	mochiMetrics = Metrics{
		RadiusCard: 24, RadiusControl: 20, RadiusGroup: 16, RadiusMicro: 12,
		HeaderBtnSize: 34, HeaderBtnRadius: 17,
		SearchBoxHeight: 46, FilterPillHeight: 30, PillHeight: 32, CardActionSize: 24,
		CardPadTop: 12, CardPadX: 14, CardPadBottom: 12,
		PillControls: true,
	}
	terminalMetrics = Metrics{
		RadiusCard: 4, RadiusControl: 3, RadiusGroup: 2, RadiusMicro: 2,
		HeaderBtnSize: 28, HeaderBtnRadius: 3,
		SearchBoxHeight: 38, FilterPillHeight: 24, PillHeight: 26, CardActionSize: 20,
		CardPadTop: 8, CardPadX: 10, CardPadBottom: 8,
		PillControls: false,
	}

	micaCardActions = CardActionStyle{
		Gap: 4, Radius: 7, Pill: false, IconSize: 13, BorderWidth: 1,
		GhostRest: true, RestBorderAlpha: 0.55, RestIconMix: 0.55,
		HoverBgAccentMix: 0.06, HoverBorderMix: 0.25, DangerHover: true,
	}
	acrylicCardActions = CardActionStyle{
		Gap: 4, Radius: 8, Pill: false, IconSize: 13, BorderWidth: 1,
		GhostRest: true, RestBorderAlpha: 0.65, RestIconMix: 0.52,
		HoverBgAccentMix: 0.08, HoverBorderMix: 0.30, DangerHover: true,
	}
	sakuraCardActions = CardActionStyle{
		Gap: 5, Pill: true, IconSize: 13, BorderWidth: 1,
		RestBgMix: 0.04, RestBorderAlpha: 0.85, RestIconMix: 0.50,
		HoverBgAccentMix: 0.12, HoverBorderMix: 0.45, DangerHover: true,
	}
	walnutCardActions = CardActionStyle{
		Gap: 4, Radius: 6, Pill: false, IconSize: 13, BorderWidth: 1,
		RestBgMix: 0.03, RestBorderAlpha: 0.90, RestIconMix: 0.55,
		HoverBgAccentMix: 0.08, HoverBorderMix: 0.35, DangerHover: true,
	}
	cyberpunkCardActions = CardActionStyle{
		Gap: 4, Radius: 4, Pill: false, IconSize: 13, BorderWidth: 1,
		RestBgMix: 0.05, RestBorderAlpha: 0.95, RestIconMix: 0.45,
		HoverBgAccentMix: 0.18, HoverBorderMix: 0.65, DangerHover: true,
	}
	goldCardActions = CardActionStyle{
		Gap: 4.5, Pill: true, IconSize: 13, BorderWidth: 1,
		RestBgMix: 0.04, RestBorderAlpha: 0.90, RestIconMix: 0.50,
		HoverBgAccentMix: 0.12, HoverBorderMix: 0.50, DangerHover: true,
	}
	monoCardActions = CardActionStyle{
		Gap: 4, Radius: 5, Pill: false, IconSize: 13, BorderWidth: 1,
		RestBorderAlpha: 0.85, RestIconMix: 0.55,
		HoverBorderMix: 0.55, DangerHover: true,
	}
	mochiCardActions = CardActionStyle{
		Gap: 5, Pill: true, IconSize: 13.5, BorderWidth: 1,
		RestBgMix: 0.04, RestBorderAlpha: 0.80, RestIconMix: 0.50,
		HoverBgAccentMix: 0.12, HoverBorderMix: 0.45, DangerHover: true,
	}
	terminalCardActions = CardActionStyle{
		Gap: 3, Radius: 2, Pill: false, IconSize: 12, BorderWidth: 1,
		RestBgMix: 0.04, RestBorderAlpha: 0.90, RestIconMix: 0.45,
		HoverBgAccentMix: 0.16, HoverBorderMix: 0.60, DangerHover: true,
	}

	micaScrollbar = ScrollbarStyle{
		TrackWidth: 10, ThumbWidth: 4.5, MinLength: 28,
		ThumbAlphaLight: 0.22, ThumbAlphaDark: 0.26,
		HoverAlphaLight: 0.42, HoverAlphaDark: 0.48,
		ActiveAlphaLight: 0.62, ActiveAlphaDark: 0.68,
		ActiveAccentMix: 0.25,
	}
	acrylicScrollbar = ScrollbarStyle{
		TrackWidth: 11, ThumbWidth: 5, MinLength: 28,
		TrackAlphaLight: 0.04, TrackAlphaDark: 0.06,
		ThumbAlphaLight: 0.24, ThumbAlphaDark: 0.28,
		HoverAlphaLight: 0.44, HoverAlphaDark: 0.50,
		ActiveAlphaLight: 0.64, ActiveAlphaDark: 0.70,
		ActiveAccentMix: 0.30,
	}
	sakuraScrollbar = ScrollbarStyle{
		TrackWidth: 12, ThumbWidth: 6, MinLength: 28,
		ThumbAlphaLight: 0.24, ThumbAlphaDark: 0.28,
		HoverAlphaLight: 0.44, HoverAlphaDark: 0.50,
		ActiveAlphaLight: 0.64, ActiveAlphaDark: 0.72,
		AccentMix: 0.32, ActiveAccentMix: 0.65,
	}
	walnutScrollbar = ScrollbarStyle{
		TrackWidth: 10, ThumbWidth: 5, Radius: 2.5, MinLength: 26,
		ThumbAlphaLight: 0.22, ThumbAlphaDark: 0.26,
		HoverAlphaLight: 0.42, HoverAlphaDark: 0.46,
		ActiveAlphaLight: 0.62, ActiveAlphaDark: 0.68,
		AccentMix: 0.24, ActiveAccentMix: 0.55,
	}
	cyberpunkScrollbar = ScrollbarStyle{
		TrackWidth: 10, ThumbWidth: 5, Radius: 1.5, MinLength: 24,
		TrackAlphaLight: 0.06, TrackAlphaDark: 0.10,
		ThumbAlphaLight: 0.30, ThumbAlphaDark: 0.36,
		HoverAlphaLight: 0.54, HoverAlphaDark: 0.62,
		ActiveAlphaLight: 0.78, ActiveAlphaDark: 0.85,
		AccentMix: 0.48, ActiveAccentMix: 0.85, TrackAccentMix: 0.35,
	}
	goldScrollbar = ScrollbarStyle{
		TrackWidth: 10, ThumbWidth: 5, MinLength: 26,
		ThumbAlphaLight: 0.24, ThumbAlphaDark: 0.28,
		HoverAlphaLight: 0.44, HoverAlphaDark: 0.50,
		ActiveAlphaLight: 0.66, ActiveAlphaDark: 0.74,
		AccentMix: 0.38, ActiveAccentMix: 0.72,
	}
	monoScrollbar = ScrollbarStyle{
		TrackWidth: 9, ThumbWidth: 5, Radius: 2, MinLength: 24,
		ThumbAlphaLight: 0.24, ThumbAlphaDark: 0.28,
		HoverAlphaLight: 0.48, HoverAlphaDark: 0.52,
		ActiveAlphaLight: 0.72, ActiveAlphaDark: 0.76,
	}
	mochiScrollbar = ScrollbarStyle{
		TrackWidth: 12, ThumbWidth: 6, MinLength: 30,
		ThumbAlphaLight: 0.24, ThumbAlphaDark: 0.28,
		HoverAlphaLight: 0.44, HoverAlphaDark: 0.50,
		ActiveAlphaLight: 0.64, ActiveAlphaDark: 0.72,
		AccentMix: 0.30, ActiveAccentMix: 0.65,
	}
	terminalScrollbar = ScrollbarStyle{
		TrackWidth: 9, ThumbWidth: 5, Square: true, Flush: true, MinLength: 20,
		TrackAlphaLight: 0.06, TrackAlphaDark: 0.09,
		ThumbAlphaLight: 0.28, ThumbAlphaDark: 0.32,
		HoverAlphaLight: 0.50, HoverAlphaDark: 0.56,
		ActiveAlphaLight: 0.72, ActiveAlphaDark: 0.80,
		AccentMix: 0.45, ActiveAccentMix: 0.80, TrackAccentMix: 0.30,
	}

	micaSwitch = SwitchStyle{
		Width: 44, Height: 24, Pill: true, KnobInset: 3.5,
		BorderWidth: 1, OffBorderAlpha: 0.60, OffAccentMix: 0.04, OffAlphaDark: 0.14,
		KnobShadowAlpha: 0.12, KnobUseAccentInk: true,
	}
	acrylicSwitch = SwitchStyle{
		Width: 46, Height: 25, Pill: true, KnobInset: 3,
		BorderWidth: 1, OffBorderAlpha: 0.65, OffAccentMix: 0.06, OffAlphaDark: 0.16,
		KnobShadowAlpha: 0.14, KnobUseAccentInk: true,
	}
	sakuraSwitch = SwitchStyle{
		Width: 48, Height: 26, Pill: true, KnobInset: 3,
		OffAccentMix: 0.14, OffAlphaDark: 0.20,
		KnobShadowAlpha: 0.14, KnobUseAccentInk: true,
	}
	walnutSwitch = SwitchStyle{
		Width: 45, Height: 24, Radius: 7, Pill: false, KnobInset: 3, KnobRadius: 4.5,
		BorderWidth: 1, OffBorderAlpha: 0.85, OffAccentMix: 0.06, OffAlphaDark: 0.18,
		KnobShadowAlpha: 0.14, KnobUseAccentInk: true,
	}
	cyberpunkSwitch = SwitchStyle{
		Width: 46, Height: 24, Radius: 5, Pill: false, KnobInset: 3, KnobRadius: 3,
		BorderWidth: 1, OffBorderAlpha: 0.95, OffAccentMix: 0.14, OffAlphaDark: 0.22,
		KnobShadowAlpha: 0, KnobUseAccentInk: true,
	}
	goldSwitch = SwitchStyle{
		Width: 46, Height: 25, Pill: true, KnobInset: 3,
		BorderWidth: 1, OffBorderAlpha: 0.88, OffAccentMix: 0.10, OffAlphaDark: 0.20,
		KnobShadowAlpha: 0.16, KnobUseAccentInk: true,
	}
	monoSwitch = SwitchStyle{
		Width: 44, Height: 24, Radius: 6, Pill: false, KnobInset: 3, KnobRadius: 3.5,
		BorderWidth: 1, OffBorderAlpha: 0.90, OffAccentMix: 0, OffAlphaDark: 0.22,
		KnobShadowAlpha: 0, KnobUseAccentInk: true,
	}
	mochiSwitch = SwitchStyle{
		Width: 48, Height: 26, Pill: true, KnobInset: 3,
		OffAccentMix: 0.12, OffAlphaDark: 0.20,
		KnobShadowAlpha: 0.14, KnobUseAccentInk: true,
	}
	terminalSwitch = SwitchStyle{
		Width: 44, Height: 22, Radius: 3, Pill: false, KnobInset: 3, KnobRadius: 1.5,
		BorderWidth: 1, OffBorderAlpha: 0.95, OffAccentMix: 0.12, OffAlphaDark: 0.20,
		KnobShadowAlpha: 0, KnobUseAccentInk: true,
	}

	micaScrollTop = ScrollTopStyle{
		Size: 34, Radius: 9, Pill: false, IconSize: 16, BorderWidth: 1,
		RestBorderAlpha: 0.70, ShadowAlphaLight: 0.10, ShadowAlphaDark: 0.28, ShadowBlur: 12, ShadowOffsetY: 4,
	}
	acrylicScrollTop = ScrollTopStyle{
		Size: 34, Radius: 10, Pill: false, IconSize: 16, BorderWidth: 1,
		RestBorderAlpha: 0.75, ShadowAlphaLight: 0.12, ShadowAlphaDark: 0.30, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	sakuraScrollTop = ScrollTopStyle{
		Size: 36, Pill: true, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.05, RestBorderAlpha: 0.85, RestBorderAccentMix: 0.25,
		ShadowAlphaLight: 0.10, ShadowAlphaDark: 0.28, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	walnutScrollTop = ScrollTopStyle{
		Size: 34, Radius: 8, Pill: false, IconSize: 15, BorderWidth: 1,
		RestBgAccentMix: 0.04, RestBorderAlpha: 0.92,
		ShadowAlphaLight: 0.12, ShadowAlphaDark: 0.30, ShadowBlur: 10, ShadowOffsetY: 3,
	}
	cyberpunkScrollTop = ScrollTopStyle{
		Size: 34, Radius: 6, Pill: false, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.08, RestBorderAlpha: 0.95, RestBorderAccentMix: 0.45,
		ShadowAlphaLight: 0.16, ShadowAlphaDark: 0.42, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	goldScrollTop = ScrollTopStyle{
		Size: 34, Pill: true, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.05, RestBorderAlpha: 0.90, RestBorderAccentMix: 0.35,
		ShadowAlphaLight: 0.14, ShadowAlphaDark: 0.36, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	monoScrollTop = ScrollTopStyle{
		Size: 34, Radius: 7, Pill: false, IconSize: 15.5, BorderWidth: 1,
		RestBorderAlpha: 0.90, ShadowAlphaLight: 0.08, ShadowAlphaDark: 0.24, ShadowBlur: 8, ShadowOffsetY: 2,
	}
	mochiScrollTop = ScrollTopStyle{
		Size: 36, Pill: true, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.04, RestBorderAlpha: 0.85, RestBorderAccentMix: 0.22,
		ShadowAlphaLight: 0.11, ShadowAlphaDark: 0.30, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	terminalScrollTop = ScrollTopStyle{
		Size: 32, Radius: 4, Pill: false, IconSize: 15, BorderWidth: 1,
		RestBgAccentMix: 0.06, RestBorderAlpha: 0.95, RestBorderAccentMix: 0.45,
		ShadowAlphaLight: 0.10, ShadowAlphaDark: 0.32, ShadowBlur: 8, ShadowOffsetY: 2,
	}

	micaOrderBadge = OrderBadgeStyle{
		Size: 18, Radius: 6, Pill: false, BorderWidth: 1, FontSize: 10.5,
		UncheckedBorderAlpha: 0.80, QueuedBgAlpha: 0.16, QueuedBorderAlpha: 0.45,
	}
	acrylicOrderBadge = OrderBadgeStyle{
		Size: 18, Radius: 6, Pill: false, BorderWidth: 1, FontSize: 10.5,
		UncheckedBorderAlpha: 0.85, QueuedBgAlpha: 0.18, QueuedBorderAlpha: 0.48,
	}
	sakuraOrderBadge = OrderBadgeStyle{
		Size: 19, Pill: true, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.05, UncheckedBorderAlpha: 0.90, QueuedBgAlpha: 0.18, QueuedBorderAlpha: 0.50,
	}
	walnutOrderBadge = OrderBadgeStyle{
		Size: 18, Radius: 5, Pill: false, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.03, UncheckedBorderAlpha: 0.90, QueuedBgAlpha: 0.16, QueuedBorderAlpha: 0.45,
	}
	cyberpunkOrderBadge = OrderBadgeStyle{
		Size: 18, Radius: 4, Pill: false, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.06, UncheckedBorderAlpha: 0.95, QueuedBgAlpha: 0.22, QueuedBorderAlpha: 0.65,
	}
	goldOrderBadge = OrderBadgeStyle{
		Size: 18, Pill: true, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.04, UncheckedBorderAlpha: 0.90, QueuedBgAlpha: 0.18, QueuedBorderAlpha: 0.55,
	}
	monoOrderBadge = OrderBadgeStyle{
		Size: 18, Radius: 5, Pill: false, BorderWidth: 1, FontSize: 10.5,
		UncheckedBorderAlpha: 0.88, QueuedBgAlpha: 0.14, QueuedBorderAlpha: 0.50,
	}
	mochiOrderBadge = OrderBadgeStyle{
		Size: 19, Pill: true, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.04, UncheckedBorderAlpha: 0.85, QueuedBgAlpha: 0.18, QueuedBorderAlpha: 0.50,
	}
	terminalOrderBadge = OrderBadgeStyle{
		Size: 17, Radius: 2, Pill: false, BorderWidth: 1, FontSize: 10,
		UncheckedBgMix: 0.05, UncheckedBorderAlpha: 0.90, QueuedBgAlpha: 0.20, QueuedBorderAlpha: 0.60,
	}

	micaTags = TagStyle{
		Radius: 6, Pill: false, PadX: 9, PadY: 2.5, Gap: 4,
		BorderWidth: 1, AppliedBorderWidth: 1.5, SuggestionBorderAlpha: 0.48,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.68, LightnessLight: 0.54, LightnessDark: 0.62, AccentMix: 0.10,
		RestBgMixLight: 0.18, RestBgAlphaDark: 0.56, HoverBgAlphaDark: 0.68,
		RestTextMixDark: 0.06, HoverTextMixDark: 0.13,
		AppliedMixLight: 0.18, AppliedHoverMixLight: 0.26, AppliedMixDark: 0.30, AppliedHoverMixDark: 0.40,
		ShadowAlphaLight: 0.06, ShadowHoverAlphaLight: 0.11, ShadowAlphaDark: 0.16, ShadowHoverAlphaDark: 0.24,
		ShadowBlur: 7, ShadowHoverBlur: 11, ShadowOffsetY: 1.5, ShadowHoverOffsetY: 3,
	}
	acrylicTags = TagStyle{
		Radius: 7, Pill: false, PadX: 9.5, PadY: 3, Gap: 4,
		BorderWidth: 1, AppliedBorderWidth: 1.5, SuggestionBorderAlpha: 0.52,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.72, LightnessLight: 0.54, LightnessDark: 0.62, AccentMix: 0.10,
		RestBgMixLight: 0.20, RestBgAlphaDark: 0.60, HoverBgAlphaDark: 0.72,
		RestTextMixDark: 0.07, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.20, AppliedHoverMixLight: 0.28, AppliedMixDark: 0.32, AppliedHoverMixDark: 0.42,
		ShadowAlphaLight: 0.07, ShadowHoverAlphaLight: 0.13, ShadowAlphaDark: 0.18, ShadowHoverAlphaDark: 0.26,
		ShadowBlur: 8, ShadowHoverBlur: 12, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
	}
	sakuraTags = TagStyle{
		Pill: true, PadX: 11, PadY: 3, Gap: 5,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.50,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.66, LightnessLight: 0.60, LightnessDark: 0.68, AccentMix: 0.22,
		RestBgMixLight: 0.22, RestBgAlphaDark: 0.64, HoverBgAlphaDark: 0.76,
		RestTextMixDark: 0.06, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.18, AppliedHoverMixLight: 0.26, AppliedMixDark: 0.30, AppliedHoverMixDark: 0.40,
		ShadowAlphaLight: 0.08, ShadowHoverAlphaLight: 0.14, ShadowAlphaDark: 0.20, ShadowHoverAlphaDark: 0.28,
		ShadowBlur: 9, ShadowHoverBlur: 14, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
	}
	walnutTags = TagStyle{
		Radius: 5, Pill: false, PadX: 9, PadY: 2.5, Gap: 4,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.55,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.60, LightnessLight: 0.50, LightnessDark: 0.60, AccentMix: 0.22,
		RestBgMixLight: 0.24, RestBgAlphaDark: 0.68, HoverBgAlphaDark: 0.78,
		RestTextMixDark: 0.07, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.20, AppliedHoverMixLight: 0.28, AppliedMixDark: 0.30, AppliedHoverMixDark: 0.40,
		ShadowAlphaLight: 0.08, ShadowHoverAlphaLight: 0.14, ShadowAlphaDark: 0.22, ShadowHoverAlphaDark: 0.30,
		ShadowBlur: 7, ShadowHoverBlur: 11, ShadowOffsetY: 2, ShadowHoverOffsetY: 3.5,
	}
	cyberpunkTags = TagStyle{
		Radius: 4, Pill: false, PadX: 9, PadY: 2.5, Gap: 4,
		BorderWidth: 1.5, AppliedBorderWidth: 2, SuggestionBorderAlpha: 0.68,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.90, LightnessLight: 0.50, LightnessDark: 0.64, AccentMix: 0.15,
		RestBgMixLight: 0.20, RestBgAlphaDark: 0.72, HoverBgAlphaDark: 0.84,
		RestTextMixDark: 0.08, HoverTextMixDark: 0.16,
		AppliedMixLight: 0.22, AppliedHoverMixLight: 0.32, AppliedMixDark: 0.36, AppliedHoverMixDark: 0.46,
		ShadowAlphaLight: 0.12, ShadowHoverAlphaLight: 0.20, ShadowAlphaDark: 0.28, ShadowHoverAlphaDark: 0.40,
		ShadowBlur: 9, ShadowHoverBlur: 14, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
	}
	goldTags = TagStyle{
		Pill: true, PadX: 10, PadY: 3, Gap: 4.5,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.58,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.65, LightnessLight: 0.50, LightnessDark: 0.62, AccentMix: 0.28,
		RestBgMixLight: 0.22, RestBgAlphaDark: 0.70, HoverBgAlphaDark: 0.80,
		RestTextMixDark: 0.07, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.20, AppliedHoverMixLight: 0.30, AppliedMixDark: 0.34, AppliedHoverMixDark: 0.44,
		ShadowAlphaLight: 0.10, ShadowHoverAlphaLight: 0.16, ShadowAlphaDark: 0.24, ShadowHoverAlphaDark: 0.34,
		ShadowBlur: 8, ShadowHoverBlur: 13, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
	}
	monoTags = TagStyle{
		Radius: 4, Pill: false, PadX: 9, PadY: 2.5, Gap: 4,
		BorderWidth: 1, AppliedBorderWidth: 1.5, SuggestionBorderAlpha: 0.55,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0, LightnessLight: 0.34, LightnessDark: 0.66, AccentMix: 0,
		RestBgMixLight: 0.10, RestBgAlphaDark: 0.75, HoverBgAlphaDark: 0.85,
		RestTextMixDark: 0.06, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.16, AppliedHoverMixLight: 0.24, AppliedMixDark: 0.28, AppliedHoverMixDark: 0.38,
	}
	mochiTags = TagStyle{
		Pill: true, PadX: 11, PadY: 3, Gap: 5,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.50,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.64, LightnessLight: 0.62, LightnessDark: 0.70, AccentMix: 0.20,
		RestBgMixLight: 0.22, RestBgAlphaDark: 0.64, HoverBgAlphaDark: 0.76,
		RestTextMixDark: 0.06, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.18, AppliedHoverMixLight: 0.26, AppliedMixDark: 0.30, AppliedHoverMixDark: 0.40,
		ShadowAlphaLight: 0.08, ShadowHoverAlphaLight: 0.14, ShadowAlphaDark: 0.20, ShadowHoverAlphaDark: 0.28,
		ShadowBlur: 9, ShadowHoverBlur: 14, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
	}
	terminalTags = TagStyle{
		Radius: 2, Pill: false, PadX: 7, PadY: 2.5, Gap: 3.5,
		BorderWidth: 1, AppliedBorderWidth: 1.5, SuggestionBorderAlpha: 0.60,
		FontSize: 10, WideFontSize: 10.5, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.55, LightnessLight: 0.42, LightnessDark: 0.58, AccentMix: 0.55,
		RestBgMixLight: 0.18, RestBgAlphaDark: 0.72, HoverBgAlphaDark: 0.85,
		RestTextMixDark: 0.08, HoverTextMixDark: 0.16,
		AppliedMixLight: 0.20, AppliedHoverMixLight: 0.30, AppliedMixDark: 0.32, AppliedHoverMixDark: 0.42,
	}
)

// All holds the 10 built-in theme presets (Default, Mica, Acrylic, and 7 solid themes).
var All = []Preset{
	{
		ID:          "default",
		Light:       LightDefault,
		Dark:        DarkDefault,
		Metrics:     DefaultMetrics,
		Motion:      defaultMotion,
		CardActions: DefaultCardActionStyle,
		Scrollbar:   DefaultScrollbarStyle,
		Switch:      DefaultSwitchStyle,
		ScrollTop:   DefaultScrollTopStyle,
		OrderBadge:  DefaultOrderBadgeStyle,
		Tags:        DefaultTagStyle,
		Name:        func(m locales.Messages) string { return m.ThemeDefault() },
		Keywords:    "default classic green solid 默认 预设 纯色",
	},
	{
		ID:          "mica",
		Light:       cloneThemeWithStyle(LightDefault, micaMetrics.RadiusControl, micaScrollbar),
		Dark:        cloneThemeWithStyle(DarkDefault, micaMetrics.RadiusControl, micaScrollbar),
		Metrics:     micaMetrics,
		Motion:      smoothMotion,
		CardActions: micaCardActions,
		Scrollbar:   micaScrollbar,
		Switch:      micaSwitch,
		ScrollTop:   micaScrollTop,
		OrderBadge:  micaOrderBadge,
		Tags:        micaTags,
		Backdrop:    &micaBackdrop,
		Name:        func(m locales.Messages) string { return m.ThemeMica() },
		Keywords:    "mica win11 fluent glass vibrancy 云母 雲母 毛玻璃 透明",
	},
	{
		ID: "acrylic",
		Light: func() *ui.Theme {
			t := buildThemeFromPalette(false, palette{
				bg: "#eef2f7", surface: "#ffffff", surfaceHover: "#f4f7fb", surfacePressed: "#e6ecf5",
				border: "#dce4ef", text: "#182235", textMuted: "#586477", accent: "#10b981", danger: "#c42b1c",
			}, acrylicMetrics, "")
			ApplyScrollbar(t, acrylicScrollbar)
			return t
		}(),
		Dark: func() *ui.Theme {
			t := buildThemeFromPalette(true, palette{
				bg: "#141720", surface: "#202430", surfaceHover: "#2a3040", surfacePressed: "#343b4f",
				border: "#3e475c", text: "#eef2fb", textMuted: "#a6b2c7", accent: "#10b981", danger: "#f87171",
			}, acrylicMetrics, "")
			ApplyScrollbar(t, acrylicScrollbar)
			return t
		}(),
		Metrics:     acrylicMetrics,
		Motion:      smoothMotion,
		CardActions: acrylicCardActions,
		Scrollbar:   acrylicScrollbar,
		Switch:      acrylicSwitch,
		ScrollTop:   acrylicScrollTop,
		OrderBadge:  acrylicOrderBadge,
		Tags:        acrylicTags,
		Backdrop:    &acrylicBackdrop,
		Name:        func(m locales.Messages) string { return m.ThemeAcrylic() },
		Keywords:    "acrylic frosted blur glass vibrancy 亚克力 壓克力 毛玻璃 磨砂 透明",
	},
	makePreset(presetSpec{
		id: "sakura",
		light: palette{
			bg: "#fff5f7", surface: "#ffffff", surfaceHover: "#fff0f4", surfacePressed: "#ffe4ec",
			border: "#f4d8e2", text: "#3a2430", textMuted: "#735564", accent: "#c92a63", danger: "#c42840",
		},
		dark: palette{
			bg: "#1c1218", surface: "#271a22", surfaceHover: "#32222c", surfacePressed: "#3d2a36",
			border: "#543b4a", text: "#faf0f4", textMuted: "#cfb2c1", accent: "#f472a6", danger: "#fb7185",
		},
		metrics: sakuraMetrics, motion: bouncyMotion, cardActions: sakuraCardActions, scrollbar: sakuraScrollbar,
		switchStyle: sakuraSwitch, scrollTop: sakuraScrollTop, orderBadge: sakuraOrderBadge, tags: sakuraTags,
		effects: Effects{Ground: GroundSakura}, surfaceOpacity: 0.94,
		name:     func(m locales.Messages) string { return m.ThemeSakura() },
		keywords: "sakura pink cherry blossom 樱花 櫻花 粉",
	}),
	makePreset(presetSpec{
		id: "walnut",
		light: palette{
			bg: "#f9f2e9", surface: "#fffaf4", surfaceHover: "#f5ece1", surfacePressed: "#ebdfd0",
			border: "#e6d7c6", text: "#26170b", textMuted: "#65503f", accent: "#b84d06", danger: "#b42d1c",
		},
		dark: palette{
			bg: "#20140b", surface: "#2b1c11", surfaceHover: "#362417", surfacePressed: "#422d1e",
			border: "#573d2a", text: "#f8f3eb", textMuted: "#ccb7a1", accent: "#fa8927", danger: "#ff6e5f",
		},
		metrics: walnutMetrics, motion: withHoverLift(smoothMotion, -1.5), cardActions: walnutCardActions, scrollbar: walnutScrollbar,
		switchStyle: walnutSwitch, scrollTop: walnutScrollTop, orderBadge: walnutOrderBadge, tags: walnutTags,
		effects: Effects{Ground: GroundWarmVignette}, surfaceOpacity: 0.95,
		name:     func(m locales.Messages) string { return m.ThemeWalnut() },
		keywords: "walnut warm amber brown wood 胡桃 暖棕",
	}),
	makePreset(presetSpec{
		id: "cyberpunk",
		light: palette{
			bg: "#f3f0ff", surface: "#ffffff", surfaceHover: "#f6f2ff", surfacePressed: "#ebe3ff",
			border: "#c4b5fd", text: "#1a1033", textMuted: "#0c6982", accent: "#d1186a", danger: "#d41942",
		},
		dark: palette{
			bg: "#0a0718", surface: "#140e29", surfaceHover: "#1e163d", surfacePressed: "#291e52",
			border: "#4b4d96", text: "#eef8ff", textMuted: "#8be0f0", accent: "#ff4da6", danger: "#ff5c7c",
		},
		metrics: cyberpunkMetrics, motion: withHoverLift(snappyMotion, -2), cardActions: cyberpunkCardActions, scrollbar: cyberpunkScrollbar,
		switchStyle: cyberpunkSwitch, scrollTop: cyberpunkScrollTop, orderBadge: cyberpunkOrderBadge, tags: cyberpunkTags,
		effects: Effects{Ground: GroundCyberpunk}, surfaceOpacity: 0.90,
		name:     func(m locales.Messages) string { return m.ThemeCyberpunk() },
		keywords: "cyberpunk neon synthwave magenta cyan 赛博朋克 賽博龐克 霓虹",
	}),
	makePreset(presetSpec{
		id: "gold",
		light: palette{
			bg: "#f8f4eb", surface: "#fffdf8", surfaceHover: "#f5efe0", surfacePressed: "#ebe2cc",
			border: "#dfd1b0", text: "#221c10", textMuted: "#66573b", accent: "#8f670e", danger: "#c53030",
		},
		dark: palette{
			bg: "#0e0d0b", surface: "#171510", surfaceHover: "#221e16", surfacePressed: "#2e281d",
			border: "#5e4e30", text: "#f7f1e3", textMuted: "#c7b68e", accent: "#e5c158", danger: "#f87171",
		},
		metrics: goldMetrics, motion: withHoverLift(smoothMotion, -2), cardActions: goldCardActions, scrollbar: goldScrollbar,
		switchStyle: goldSwitch, scrollTop: goldScrollTop, orderBadge: goldOrderBadge, tags: goldTags,
		effects: Effects{Ground: GroundGold}, surfaceOpacity: 0.94,
		name:     func(m locales.Messages) string { return m.ThemeGold() },
		keywords: "gold obsidian luxury champagne amber 曜金 黑金 鎏金 金色",
	}),
	makePreset(presetSpec{
		id: "mono",
		light: palette{
			bg: "#ffffff", surface: "#ffffff", surfaceHover: "#f5f5f5", surfacePressed: "#e5e5e5",
			border: "#262626", text: "#0a0a0a", textMuted: "#525252", accent: "#111111", danger: "#c81e1e",
		},
		dark: palette{
			bg: "#090909", surface: "#121212", surfaceHover: "#1c1c1c", surfacePressed: "#272727",
			border: "#484848", text: "#fafafa", textMuted: "#ababab", accent: "#f5f5f5", danger: "#f87171",
		},
		metrics: monoMetrics, motion: withHoverLift(snappyMotion, -1), cardActions: monoCardActions, scrollbar: monoScrollbar,
		switchStyle: monoSwitch, scrollTop: monoScrollTop, orderBadge: monoOrderBadge, tags: monoTags,
		name:     func(m locales.Messages) string { return m.ThemeMono() },
		keywords: "mono monochrome minimal ink black white 极简黑白 極簡黑白 黑白 极简",
	}),
	makePreset(presetSpec{
		id: "mochi",
		light: palette{
			bg: "#f7f3ff", surface: "#ffffff", surfaceHover: "#f9f5ff", surfacePressed: "#eee6ff",
			border: "#e6dcf8", text: "#34264a", textMuted: "#675780", accent: "#7c3aed", danger: "#c81e1e",
		},
		dark: palette{
			bg: "#181424", surface: "#231d33", surfaceHover: "#2d2642", surfacePressed: "#372f50",
			border: "#4c416e", text: "#f3efff", textMuted: "#bfb3d9", accent: "#a78bfa", danger: "#fb7185",
		},
		metrics: mochiMetrics, motion: withHoverLift(bouncyMotion, -3.5), cardActions: mochiCardActions, scrollbar: mochiScrollbar,
		switchStyle: mochiSwitch, scrollTop: mochiScrollTop, orderBadge: mochiOrderBadge, tags: mochiTags,
		effects: Effects{Ground: GroundMochiSparkles}, surfaceOpacity: 0.93,
		name:     func(m locales.Messages) string { return m.ThemeMochi() },
		keywords: "mochi lavender purple violet 麻薯 麻糬 紫",
	}),
	makePreset(presetSpec{
		id: "terminal",
		light: palette{
			bg: "#f2f5f2", surface: "#fbfdfb", surfaceHover: "#edf3ed", surfacePressed: "#e0ebe0",
			border: "#cad9ca", text: "#0d220d", textMuted: "#446144", accent: "#15803d", danger: "#c81e1e",
		},
		dark: palette{
			bg: "#070c07", surface: "#0d160d", surfaceHover: "#152315", surfacePressed: "#1c2f1c",
			border: "#2f5a2f", text: "#c8fac4", textMuted: "#82c97e", accent: "#34d369", danger: "#ff6b63",
		},
		metrics: terminalMetrics, motion: withHoverLift(snappyMotion, 0), cardActions: terminalCardActions, scrollbar: terminalScrollbar,
		switchStyle: terminalSwitch, scrollTop: terminalScrollTop, orderBadge: terminalOrderBadge, tags: terminalTags,
		effects: Effects{Scanlines: true}, font: defaultTerminalFontForOS(runtime.GOOS),
		name:     func(m locales.Messages) string { return m.ThemeTerminal() },
		keywords: "terminal phosphor matrix green 终端 終端 极客",
	}),
}

// ByID returns the matching Preset for id, falling back to "default".
func ByID(id string) Preset {
	norm := store.NormalizeThemeID(id)
	for _, p := range All {
		if p.ID == norm {
			return p
		}
	}
	return All[0]
}

// ShadowAlpha returns light or dark shadow opacity based on t.Dark.
func ShadowAlpha(t *ui.Theme, light, dark float32) float32 {
	if t.Dark {
		return dark
	}
	return light
}

// SurfaceBg returns Surface or SurfaceHover according to hovered.
func SurfaceBg(t *ui.Theme, hovered bool) ui.Color {
	if hovered {
		return t.SurfaceHover
	}
	return t.Surface
}

// ThemeSourceFor maps a color mode string to mygo.ThemeSource.
func ThemeSourceFor(mode string) mygo.ThemeSource {
	switch mode {
	case "dark":
		return mygo.ThemeDark
	case "light":
		return mygo.ThemeLight
	default:
		return mygo.ThemeSystem
	}
}

// ApplyAccent updates accent and derived hover/pressed/text colors on t.
// The accent color itself is preserved as-is, and AccentText switches to dark
// ink only on genuinely bright accents so brand accents like #10b981 keep crisp
// white inverted text.
func ApplyAccent(t *ui.Theme, accent ui.Color, dark bool) {
	solid := ui.RGB(accent.R, accent.G, accent.B)
	t.Accent = solid
	t.InactiveAccent = solid
	if dark {
		t.AccentHover = solid.Mix(ui.RGB(255, 255, 255), 0.16)
		t.AccentPressed = solid.Mix(ui.RGB(0, 0, 0), 0.18)
	} else {
		t.AccentHover = solid.Mix(ui.RGB(0, 0, 0), 0.14)
		t.AccentPressed = solid.Mix(ui.RGB(0, 0, 0), 0.26)
	}
	luma := 0.299*float32(solid.R)/255 + 0.587*float32(solid.G)/255 + 0.114*float32(solid.B)/255
	if luma > 0.64 {
		t.AccentText = colorInkDark
	} else {
		t.AccentText = colorWhite
	}
}

// ApplyBackground updates Background on t.
func ApplyBackground(t *ui.Theme, bg ui.Color) {
	t.Background = ui.RGB(bg.R, bg.G, bg.B)
}

// ApplySurface updates Surface and derives SurfaceHover/SurfacePressed on t.
func ApplySurface(t *ui.Theme, surface ui.Color) {
	solid := ui.RGB(surface.R, surface.G, surface.B)
	t.Surface = solid
	if Luminance(solid) < 0.2 {
		t.SurfaceHover = solid.Mix(colorWhite, 0.06)
		t.SurfacePressed = solid.Mix(colorWhite, 0.12)
	} else {
		t.SurfaceHover = solid.Mix(colorBlack, 0.04)
		t.SurfacePressed = solid.Mix(colorBlack, 0.08)
	}
}

// ApplySurfaceOpacity scales Surface, SurfaceHover, and SurfacePressed alpha on t.
func ApplySurfaceOpacity(t *ui.Theme, opacity float32) {
	if opacity <= 0 {
		return
	}
	alpha := max(float32(0.05), min(opacity, 1))
	t.Surface = ui.RGB(t.Surface.R, t.Surface.G, t.Surface.B).Alpha(alpha)
	t.SurfaceHover = ui.RGB(t.SurfaceHover.R, t.SurfaceHover.G, t.SurfaceHover.B).Alpha(min(1, alpha+0.04))
	t.SurfacePressed = ui.RGB(t.SurfacePressed.R, t.SurfacePressed.G, t.SurfacePressed.B).Alpha(min(1, alpha+0.08))
}

// ApplyBorder updates Border on t.
func ApplyBorder(t *ui.Theme, border ui.Color) {
	t.Border = ui.RGB(border.R, border.G, border.B)
}

// ApplyText updates Text and derives TextMuted on t.
func ApplyText(t *ui.Theme, text ui.Color) {
	solid := ui.RGB(text.R, text.G, text.B)
	t.Text = solid
	if t.Surface.A < 255 {
		t.TextMuted = solid.Alpha(0.72)
	} else {
		t.TextMuted = solid.Mix(t.Surface, 0.35)
	}
}

// ResolveOptions configures theme resolution for a window frame.
type ResolveOptions struct {
	ThemeID         string
	ColorMode       string
	AccentColor     string
	BackgroundColor string
	SurfaceColor    string
	SurfaceOpacity  float32
	BorderColor     string
	TextColor       string
	FontFamily      string
	SystemDark      bool
	Vibrancy        bool
	TextScale       float32
}

// Resolve computes the effective *ui.Theme from user preferences and system state.
func Resolve(opts ResolveOptions) *ui.Theme {
	useDark := opts.SystemDark
	switch opts.ColorMode {
	case "dark":
		useDark = true
	case "light":
		useDark = false
	}
	preset := ByID(opts.ThemeID)
	base := preset.ThemeFor(useDark)
	vibrancy := opts.Vibrancy && preset.Backdrop != nil
	scale := opts.TextScale
	accentHex := store.NormalizeHexColor(opts.AccentColor)
	bgHex := store.NormalizeHexColor(opts.BackgroundColor)
	surfaceHex := store.NormalizeHexColor(opts.SurfaceColor)
	borderHex := store.NormalizeHexColor(opts.BorderColor)
	textHex := store.NormalizeHexColor(opts.TextColor)
	fontFamily := strings.TrimSpace(opts.FontFamily)
	if !vibrancy && (scale <= 0 || scale == 1) && accentHex == "" && bgHex == "" && surfaceHex == "" && opts.SurfaceOpacity <= 0 && borderHex == "" && textHex == "" && fontFamily == "" {
		return base
	}
	cloned := *base
	if fontFamily != "" {
		cloned.Font = fontFamily
	}
	if scale > 0 && scale != 1 {
		cloned.FontSize *= scale
		cloned.Spacing *= scale
	}
	if bgHex != "" {
		ApplyBackground(&cloned, ui.Hex(bgHex))
	}
	if surfaceHex != "" {
		ApplySurface(&cloned, ui.Hex(surfaceHex))
	}
	if vibrancy {
		p := preset.Backdrop
		if useDark {
			baseSurface := ui.RGB(255, 255, 255)
			hoverSurface, pressSurface := baseSurface, baseSurface
			if surfaceHex != "" {
				baseSurface = cloned.Surface
				hoverSurface = cloned.SurfaceHover
				pressSurface = cloned.SurfacePressed
			}
			cloned.Surface = baseSurface.Alpha(p.SurfaceDark)
			cloned.SurfaceHover = hoverSurface.Alpha(p.SurfaceHoverDark)
			cloned.SurfacePressed = pressSurface.Alpha(p.SurfacePressDark)
			cloned.Border = ui.RGB(255, 255, 255).Alpha(p.BorderDark)
			cloned.Text = ui.RGB(245, 246, 248)
			if p.IsMica {
				cloned.TextMuted = ui.RGBA(255, 255, 255, 0.74)
			} else {
				cloned.TextMuted = ui.RGBA(255, 255, 255, 0.78)
			}
		} else {
			cloned.Surface = cloned.Surface.Alpha(p.SurfaceLight)
			cloned.SurfaceHover = cloned.SurfaceHover.Alpha(p.SurfaceHoverLight)
			cloned.SurfacePressed = cloned.SurfacePressed.Alpha(p.SurfacePressLight)
			cloned.Border = ui.RGBA(0, 0, 0, p.BorderLight)
			if p.IsMica {
				cloned.TextMuted = cloned.Text.Alpha(0.70)
			} else {
				cloned.TextMuted = cloned.Text.Alpha(0.74)
			}
		}
	}
	if opts.SurfaceOpacity > 0 {
		ApplySurfaceOpacity(&cloned, opts.SurfaceOpacity)
	}
	if borderHex != "" {
		ApplyBorder(&cloned, ui.Hex(borderHex))
		if vibrancy {
			if useDark {
				cloned.Border = cloned.Border.Alpha(preset.Backdrop.BorderDark)
			} else {
				cloned.Border = cloned.Border.Alpha(preset.Backdrop.BorderLight)
			}
		}
	}
	if textHex != "" {
		ApplyText(&cloned, ui.Hex(textHex))
	}
	if accentHex != "" {
		ApplyAccent(&cloned, ui.Hex(accentHex), useDark)
	}
	ApplyScrollbar(&cloned, preset.Scrollbar)
	return &cloned
}

// RootBackground returns the root panel background color taking vibrancy and theme into account.
func RootBackground(themeID string, t *ui.Theme, usingVibrancy bool) ui.Color {
	preset := ByID(themeID)
	if !usingVibrancy || preset.Backdrop == nil {
		return t.Background
	}
	p := preset.Backdrop
	if t.Dark {
		if p.RootOverlayDark <= 0 {
			return ui.Transparent
		}
		// 冷调深色中和 Win11 DWM Acrylic 原生暖灰雾感。
		return ui.RGBA(18, 20, 26, p.RootOverlayDark)
	}
	if p.RootOverlayLight <= 0 {
		return ui.Transparent
	}
	// 纯白面纱中和 Win11 DWM 暖灰/米白偏色，同时保持背景色彩通透度。
	return ui.RGBA(255, 255, 255, p.RootOverlayLight)
}

// FloatingSurface returns the surface color for floating menus/popovers.
func FloatingSurface(themeID string, t *ui.Theme, usingVibrancy bool) ui.Color {
	if !usingVibrancy {
		return t.Surface
	}
	base := ByID(themeID).ThemeFor(t.Dark)
	if t.Dark {
		return base.Surface.Alpha(0.90)
	}
	return base.Surface.Alpha(0.94)
}

// TooltipColors returns the background and border colors for a tooltip.
func TooltipColors(themeID string, t *ui.Theme) (bg, border ui.Color) {
	base := ByID(themeID).ThemeFor(t.Dark)
	if t.Dark {
		return base.Surface.Mix(t.Accent, 0.16), t.Accent.Alpha(0.36)
	}
	return base.Surface.Mix(t.Accent, 0.08), t.Accent.Alpha(0.28)
}
