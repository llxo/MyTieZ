package theme

import (
	"runtime"
	"strings"

	"mytiez/internal/store"
	"mytiez/internal/theme/builtin"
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

var (
	// LightDefault is the default light color theme for MyTieZ.
	LightDefault = loadDefaultTheme(false)
	// DarkDefault is the default dark color theme for MyTieZ.
	DarkDefault = loadDefaultTheme(true)
)

func loadDefaultTheme(dark bool) *ui.Theme {
	m := loadBuiltinManifest(builtin.FS, "default")
	cols := m.Light
	if dark {
		cols = m.Dark
	}
	t := buildThemeFromColorMap(dark, cols, DefaultMetrics, "")
	ApplyScrollbar(t, DefaultScrollbarStyle)
	return t
}

func cloneThemeWithStyle(base *ui.Theme, radius float32, sb ScrollbarStyle) *ui.Theme {
	cloned := *base
	cloned.Radius = radius
	ApplyScrollbar(&cloned, sb)
	return &cloned
}

type presetSpec struct {
	id          string
	metrics     Metrics
	motion      Motion
	cardActions CardActionStyle
	scrollbar   ScrollbarStyle
	switchStyle SwitchStyle
	scrollTop   ScrollTopStyle
	orderBadge  OrderBadgeStyle
	tags        TagStyle
	name        func(locales.Messages) string
	keywords    string
}

func makeBuiltinPreset(spec presetSpec) Preset {
	m := loadBuiltinManifest(builtin.FS, spec.id)
	font := firstFontFamily(m.Fonts.Body)
	if spec.id == "terminal" {
		font = defaultTerminalFontForOS(runtime.GOOS)
	}
	var light, dark *ui.Theme
	if spec.id == "default" {
		light = LightDefault
		dark = DarkDefault
	} else if spec.id == "mica" {
		light = cloneThemeWithStyle(LightDefault, spec.metrics.RadiusControl, spec.scrollbar)
		dark = cloneThemeWithStyle(DarkDefault, spec.metrics.RadiusControl, spec.scrollbar)
	} else {
		light = buildThemeFromColorMap(false, m.Light, spec.metrics, font)
		dark = buildThemeFromColorMap(true, m.Dark, spec.metrics, font)
		if m.SurfaceOpacity > 0 {
			ApplySurfaceOpacity(light, m.SurfaceOpacity)
			ApplySurfaceOpacity(dark, m.SurfaceOpacity)
		}
		ApplyScrollbar(light, spec.scrollbar)
		ApplyScrollbar(dark, spec.scrollbar)
	}
	motion := spec.motion
	cardStyle := cloneCardStyle(m.Card)
	if cardStyle != nil && cardStyle.HoverLift != nil {
		motion.CardHoverLift = *cardStyle.HoverLift
	}
	return Preset{
		ID:             spec.id,
		Version:        m.Version,
		Author:         m.Author,
		Description:    m.Description,
		Builtin:        true,
		Light:          light,
		Dark:           dark,
		Metrics:        spec.metrics,
		Motion:         motion,
		Card:           cardStyle,
		Chrome:         cloneChromeStyle(m.Chrome),
		CardActions:    spec.cardActions,
		Scrollbar:      spec.scrollbar,
		Switch:         spec.switchStyle,
		ScrollTop:      spec.scrollTop,
		OrderBadge:     spec.orderBadge,
		Tags:           spec.tags,
		Backdrop:       backdropPresetFor(m.Backdrop),
		Effects:        effectsFromManifest(m.Effects),
		SurfaceOpacity: m.SurfaceOpacity,
		Font:           font,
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
)

func backdropPresetFor(kind string) *BackdropPreset {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "mica":
		b := micaBackdrop
		return &b
	case "acrylic":
		b := acrylicBackdrop
		return &b
	default:
		return nil
	}
}

var (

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
	auroraMetrics = Metrics{
		RadiusCard: 18, RadiusControl: 14, RadiusGroup: 12, RadiusMicro: 8,
		HeaderBtnSize: 33, HeaderBtnRadius: 16.5,
		SearchBoxHeight: 44, FilterPillHeight: 28, PillHeight: 30, CardActionSize: 23,
		CardPadTop: 11, CardPadX: 13, CardPadBottom: 11,
		PillControls: true,
	}
	cyberpunkMetrics = Metrics{
		RadiusCard: 5, RadiusControl: 4, RadiusGroup: 3, RadiusMicro: 2,
		HeaderBtnSize: 31, HeaderBtnRadius: 3,
		SearchBoxHeight: 42, FilterPillHeight: 26, PillHeight: 28, CardActionSize: 22,
		CardPadTop: 9, CardPadX: 12, CardPadBottom: 10,
		PillControls: false,
	}
	goldMetrics = Metrics{
		RadiusCard: 12, RadiusControl: 9, RadiusGroup: 7, RadiusMicro: 4,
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
	matchaMetrics = Metrics{
		RadiusCard: 20, RadiusControl: 16, RadiusGroup: 14, RadiusMicro: 9,
		HeaderBtnSize: 34, HeaderBtnRadius: 17,
		SearchBoxHeight: 45, FilterPillHeight: 29, PillHeight: 31, CardActionSize: 23,
		CardPadTop: 11, CardPadX: 14, CardPadBottom: 12,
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
	auroraCardActions = CardActionStyle{
		Gap: 4.5, Pill: true, IconSize: 13, BorderWidth: 1,
		GhostRest: true, RestBorderAlpha: 0.72, RestIconMix: 0.48,
		HoverBgAccentMix: 0.16, HoverBorderMix: 0.55, DangerHover: true,
	}
	cyberpunkCardActions = CardActionStyle{
		Gap: 4, Radius: 3, Pill: false, IconSize: 13, BorderWidth: 1,
		RestBgMix: 0.06, RestBorderAlpha: 0.95, RestIconMix: 0.40,
		HoverBgAccentMix: 0.22, HoverBorderMix: 0.75, DangerHover: true,
	}
	goldCardActions = CardActionStyle{
		Gap: 4.5, Pill: true, IconSize: 13, BorderWidth: 1,
		RestBgMix: 0.03, RestBorderAlpha: 0.85, RestIconMix: 0.45,
		HoverBgAccentMix: 0.16, HoverBorderMix: 0.72, DangerHover: true,
	}
	monoCardActions = CardActionStyle{
		Gap: 4, Radius: 5, Pill: false, IconSize: 13, BorderWidth: 1,
		RestBorderAlpha: 0.85, RestIconMix: 0.55,
		HoverBorderMix: 0.55, DangerHover: true,
	}
	matchaCardActions = CardActionStyle{
		Gap: 5, Pill: true, IconSize: 13, BorderWidth: 1,
		GhostRest: true, RestBorderAlpha: 0.80, RestIconMix: 0.50,
		HoverBgAccentMix: 0.14, HoverBorderMix: 0.45, DangerHover: true,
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
	auroraScrollbar = ScrollbarStyle{
		TrackWidth: 11, ThumbWidth: 5.5, MinLength: 28,
		ThumbAlphaLight: 0.24, ThumbAlphaDark: 0.28,
		HoverAlphaLight: 0.44, HoverAlphaDark: 0.52,
		ActiveAlphaLight: 0.66, ActiveAlphaDark: 0.74,
		AccentMix: 0.36, ActiveAccentMix: 0.68,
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
	matchaScrollbar = ScrollbarStyle{
		TrackWidth: 11, ThumbWidth: 5.5, MinLength: 28,
		ThumbAlphaLight: 0.22, ThumbAlphaDark: 0.26,
		HoverAlphaLight: 0.42, HoverAlphaDark: 0.48,
		ActiveAlphaLight: 0.62, ActiveAlphaDark: 0.70,
		AccentMix: 0.30, ActiveAccentMix: 0.60,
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
	auroraSwitch = SwitchStyle{
		Width: 46, Height: 25, Pill: true, KnobInset: 3,
		BorderWidth: 1, OffBorderAlpha: 0.75, OffAccentMix: 0.10, OffAlphaDark: 0.18,
		KnobShadowAlpha: 0.14, KnobUseAccentInk: true,
	}
	cyberpunkSwitch = SwitchStyle{
		Width: 46, Height: 24, Radius: 3, Pill: false, KnobInset: 3, KnobRadius: 2,
		BorderWidth: 1, OffBorderAlpha: 0.95, OffAccentMix: 0.16, OffAlphaDark: 0.24,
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
	matchaSwitch = SwitchStyle{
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
	auroraScrollTop = ScrollTopStyle{
		Size: 35, Pill: true, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.05, RestBorderAlpha: 0.85, RestBorderAccentMix: 0.35,
		ShadowAlphaLight: 0.12, ShadowAlphaDark: 0.34, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	cyberpunkScrollTop = ScrollTopStyle{
		Size: 34, Radius: 4, Pill: false, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.10, RestBorderAlpha: 0.95, RestBorderAccentMix: 0.55,
		ShadowAlphaLight: 0.16, ShadowAlphaDark: 0.42, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	goldScrollTop = ScrollTopStyle{
		Size: 34, Pill: true, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.06, RestBorderAlpha: 0.92, RestBorderAccentMix: 0.55,
		ShadowAlphaLight: 0.14, ShadowAlphaDark: 0.40, ShadowBlur: 14, ShadowOffsetY: 4,
	}
	monoScrollTop = ScrollTopStyle{
		Size: 34, Radius: 7, Pill: false, IconSize: 15.5, BorderWidth: 1,
		RestBorderAlpha: 0.90, ShadowAlphaLight: 0.08, ShadowAlphaDark: 0.24, ShadowBlur: 8, ShadowOffsetY: 2,
	}
	matchaScrollTop = ScrollTopStyle{
		Size: 35, Pill: true, IconSize: 16, BorderWidth: 1,
		RestBgAccentMix: 0.04, RestBorderAlpha: 0.85, RestBorderAccentMix: 0.25,
		ShadowAlphaLight: 0.10, ShadowAlphaDark: 0.28, ShadowBlur: 12, ShadowOffsetY: 4,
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
	auroraOrderBadge = OrderBadgeStyle{
		Size: 18, Pill: true, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.04, UncheckedBorderAlpha: 0.85, QueuedBgAlpha: 0.18, QueuedBorderAlpha: 0.55,
	}
	cyberpunkOrderBadge = OrderBadgeStyle{
		Size: 18, Radius: 3, Pill: false, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.08, UncheckedBorderAlpha: 0.95, QueuedBgAlpha: 0.24, QueuedBorderAlpha: 0.75,
	}
	goldOrderBadge = OrderBadgeStyle{
		Size: 18, Pill: true, BorderWidth: 1, FontSize: 10.5,
		UncheckedBgMix: 0.04, UncheckedBorderAlpha: 0.90, QueuedBgAlpha: 0.18, QueuedBorderAlpha: 0.55,
	}
	monoOrderBadge = OrderBadgeStyle{
		Size: 18, Radius: 5, Pill: false, BorderWidth: 1, FontSize: 10.5,
		UncheckedBorderAlpha: 0.88, QueuedBgAlpha: 0.14, QueuedBorderAlpha: 0.50,
	}
	matchaOrderBadge = OrderBadgeStyle{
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
	auroraTags = TagStyle{
		Pill: true, PadX: 10, PadY: 3, Gap: 4.5,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.55,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.74, LightnessLight: 0.54, LightnessDark: 0.64, AccentMix: 0.25,
		RestBgMixLight: 0.18, RestBgAlphaDark: 0.66, HoverBgAlphaDark: 0.78,
		RestTextMixDark: 0.07, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.18, AppliedHoverMixLight: 0.28, AppliedMixDark: 0.32, AppliedHoverMixDark: 0.44,
		ShadowAlphaLight: 0.08, ShadowHoverAlphaLight: 0.14, ShadowAlphaDark: 0.20, ShadowHoverAlphaDark: 0.30,
		ShadowBlur: 8, ShadowHoverBlur: 13, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
	}
	cyberpunkTags = TagStyle{
		Radius: 2, Pill: false, PadX: 8, PadY: 2.5, Gap: 4,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.72,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.92, LightnessLight: 0.48, LightnessDark: 0.64, AccentMix: 0.25,
		RestBgMixLight: 0.18, RestBgAlphaDark: 0.74, HoverBgAlphaDark: 0.86,
		RestTextMixDark: 0.08, HoverTextMixDark: 0.16,
		AppliedMixLight: 0.22, AppliedHoverMixLight: 0.32, AppliedMixDark: 0.36, AppliedHoverMixDark: 0.48,
		ShadowAlphaLight: 0.10, ShadowHoverAlphaLight: 0.18, ShadowAlphaDark: 0.26, ShadowHoverAlphaDark: 0.40,
		ShadowBlur: 8, ShadowHoverBlur: 14, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
	}
	goldTags = TagStyle{
		Pill: true, PadX: 10, PadY: 3, Gap: 4.5,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.65,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.62, LightnessLight: 0.48, LightnessDark: 0.62, AccentMix: 0.42,
		RestBgMixLight: 0.16, RestBgAlphaDark: 0.74, HoverBgAlphaDark: 0.86,
		RestTextMixDark: 0.06, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.18, AppliedHoverMixLight: 0.28, AppliedMixDark: 0.32, AppliedHoverMixDark: 0.44,
		ShadowAlphaLight: 0.09, ShadowHoverAlphaLight: 0.15, ShadowAlphaDark: 0.26, ShadowHoverAlphaDark: 0.38,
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
	matchaTags = TagStyle{
		Pill: true, PadX: 10.5, PadY: 3, Gap: 5,
		BorderWidth: 1.25, AppliedBorderWidth: 1.75, SuggestionBorderAlpha: 0.52,
		FontSize: 10.5, WideFontSize: 11, FontWeight: 600, AppliedFontWeight: 700,
		Saturation: 0.58, LightnessLight: 0.52, LightnessDark: 0.64, AccentMix: 0.30,
		RestBgMixLight: 0.22, RestBgAlphaDark: 0.66, HoverBgAlphaDark: 0.78,
		RestTextMixDark: 0.06, HoverTextMixDark: 0.14,
		AppliedMixLight: 0.18, AppliedHoverMixLight: 0.26, AppliedMixDark: 0.30, AppliedHoverMixDark: 0.40,
		ShadowAlphaLight: 0.08, ShadowHoverAlphaLight: 0.14, ShadowAlphaDark: 0.20, ShadowHoverAlphaDark: 0.28,
		ShadowBlur: 8, ShadowHoverBlur: 13, ShadowOffsetY: 2, ShadowHoverOffsetY: 4,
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
	makeBuiltinPreset(presetSpec{
		id: "default", metrics: DefaultMetrics, motion: defaultMotion, cardActions: DefaultCardActionStyle,
		scrollbar: DefaultScrollbarStyle, switchStyle: DefaultSwitchStyle, scrollTop: DefaultScrollTopStyle,
		orderBadge: DefaultOrderBadgeStyle, tags: DefaultTagStyle,
		name:     func(m locales.Messages) string { return m.ThemeDefault() },
		keywords: "default classic green solid 默认 预设 纯色",
	}),
	makeBuiltinPreset(presetSpec{
		id: "mica", metrics: micaMetrics, motion: smoothMotion, cardActions: micaCardActions,
		scrollbar: micaScrollbar, switchStyle: micaSwitch, scrollTop: micaScrollTop,
		orderBadge: micaOrderBadge, tags: micaTags,
		name:     func(m locales.Messages) string { return m.ThemeMica() },
		keywords: "mica win11 fluent glass vibrancy 云母 雲母 毛玻璃 透明",
	}),
	makeBuiltinPreset(presetSpec{
		id: "acrylic", metrics: acrylicMetrics, motion: smoothMotion, cardActions: acrylicCardActions,
		scrollbar: acrylicScrollbar, switchStyle: acrylicSwitch, scrollTop: acrylicScrollTop,
		orderBadge: acrylicOrderBadge, tags: acrylicTags,
		name:     func(m locales.Messages) string { return m.ThemeAcrylic() },
		keywords: "acrylic frosted blur glass vibrancy 亚克力 壓克力 毛玻璃 磨砂 透明",
	}),
	makeBuiltinPreset(presetSpec{
		id: "sakura", metrics: sakuraMetrics, motion: bouncyMotion, cardActions: sakuraCardActions,
		scrollbar: sakuraScrollbar, switchStyle: sakuraSwitch, scrollTop: sakuraScrollTop,
		orderBadge: sakuraOrderBadge, tags: sakuraTags,
		name:     func(m locales.Messages) string { return m.ThemeSakura() },
		keywords: "sakura pink cherry blossom 樱花 櫻花 粉",
	}),
	makeBuiltinPreset(presetSpec{
		id: "aurora", metrics: auroraMetrics, motion: withHoverLift(smoothMotion, -2.5), cardActions: auroraCardActions,
		scrollbar: auroraScrollbar, switchStyle: auroraSwitch, scrollTop: auroraScrollTop,
		orderBadge: auroraOrderBadge, tags: auroraTags,
		name:     func(m locales.Messages) string { return m.ThemeAurora() },
		keywords: "aurora frost polar emerald violet glow 极光 冰霜 极地",
	}),
	makeBuiltinPreset(presetSpec{
		id: "cyberpunk", metrics: cyberpunkMetrics, motion: withHoverLift(snappyMotion, -2), cardActions: cyberpunkCardActions,
		scrollbar: cyberpunkScrollbar, switchStyle: cyberpunkSwitch, scrollTop: cyberpunkScrollTop,
		orderBadge: cyberpunkOrderBadge, tags: cyberpunkTags,
		name:     func(m locales.Messages) string { return m.ThemeCyberpunk() },
		keywords: "cyberpunk neon synthwave magenta cyan 赛博朋克 賽博龐克 霓虹",
	}),
	makeBuiltinPreset(presetSpec{
		id: "gold", metrics: goldMetrics, motion: withHoverLift(smoothMotion, -2), cardActions: goldCardActions,
		scrollbar: goldScrollbar, switchStyle: goldSwitch, scrollTop: goldScrollTop,
		orderBadge: goldOrderBadge, tags: goldTags,
		name:     func(m locales.Messages) string { return m.ThemeGold() },
		keywords: "gold obsidian luxury champagne amber 曜金 黑金 鎏金 金色",
	}),
	makeBuiltinPreset(presetSpec{
		id: "mono", metrics: monoMetrics, motion: withHoverLift(snappyMotion, -1), cardActions: monoCardActions,
		scrollbar: monoScrollbar, switchStyle: monoSwitch, scrollTop: monoScrollTop,
		orderBadge: monoOrderBadge, tags: monoTags,
		name:     func(m locales.Messages) string { return m.ThemeMono() },
		keywords: "mono monochrome minimal ink black white 极简黑白 極簡黑白 黑白 极简",
	}),
	makeBuiltinPreset(presetSpec{
		id: "matcha", metrics: matchaMetrics, motion: withHoverLift(bouncyMotion, -2), cardActions: matchaCardActions,
		scrollbar: matchaScrollbar, switchStyle: matchaSwitch, scrollTop: matchaScrollTop,
		orderBadge: matchaOrderBadge, tags: matchaTags,
		name:     func(m locales.Messages) string { return m.ThemeMatcha() },
		keywords: "matcha tea green bamboo washi kyoto 抹茶 茶绿 京都",
	}),
	makeBuiltinPreset(presetSpec{
		id: "terminal", metrics: terminalMetrics, motion: withHoverLift(snappyMotion, 0), cardActions: terminalCardActions,
		scrollbar: terminalScrollbar, switchStyle: terminalSwitch, scrollTop: terminalScrollTop,
		orderBadge: terminalOrderBadge, tags: terminalTags,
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
	return ResolvePreset(ByID(opts.ThemeID), opts)
}

// ResolvePreset computes the effective *ui.Theme for preset from user preferences and system state.
func ResolvePreset(preset Preset, opts ResolveOptions) *ui.Theme {
	useDark := opts.SystemDark
	switch opts.ColorMode {
	case "dark":
		useDark = true
	case "light":
		useDark = false
	}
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
