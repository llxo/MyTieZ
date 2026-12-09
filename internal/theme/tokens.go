package theme

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"mytiez/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// RadiusPill represents a fully rounded pill corner radius.
const RadiusPill float32 = 9999

// Metrics defines the corner radii, control heights, and card padding for a theme.
type Metrics struct {
	RadiusCard       float32
	RadiusControl    float32
	RadiusGroup      float32
	RadiusMicro      float32
	HeaderBtnSize    float32
	HeaderBtnRadius  float32
	SearchBoxHeight  float32
	FilterPillHeight float32
	PillHeight       float32
	CardActionSize   float32
	CardPadTop       float32
	CardPadX         float32
	CardPadBottom    float32
	PillControls     bool
}

// SearchRadius returns the corner radius for search boxes.
func (m Metrics) SearchRadius() float32 {
	if m.PillControls {
		return m.SearchBoxHeight / 2
	}
	return m.RadiusControl
}

// ControlRadius returns the corner radius for a pill or button of height h.
func (m Metrics) ControlRadius(h float32) float32 {
	if m.PillControls && h > 0 {
		return h / 2
	}
	return m.RadiusGroup
}

// FilterRadius returns the corner radius for filter tabs.
func (m Metrics) FilterRadius() float32 {
	if m.PillControls {
		return m.FilterPillHeight / 2
	}
	return m.RadiusMicro
}

// DefaultMetrics holds the baseline MyTieZ geometry metrics.
var DefaultMetrics = Metrics{
	RadiusCard:       18,
	RadiusControl:    14,
	RadiusGroup:      12,
	RadiusMicro:      6,
	HeaderBtnSize:    32,
	HeaderBtnRadius:  10,
	SearchBoxHeight:  44,
	FilterPillHeight: 28,
	PillHeight:       30,
	CardActionSize:   22,
	CardPadTop:       10,
	CardPadX:         12,
	CardPadBottom:    11,
	PillControls:     false,
}

// Motion defines the animation transitions, hover lift, and spring physics for a theme.
type Motion struct {
	Color         ui.ElementTransition
	Card          ui.ElementTransition
	CardPose      ui.Animation
	CardHoverLift float32
	SettingsEnter ui.ElementTransition
	ListMove      *ui.Animation
	SwitchMs      time.Duration
}

var (
	defaultMotion = Motion{
		Color: ui.ElementTransition{
			Colors:   true,
			Duration: 140 * time.Millisecond,
		},
		Card: ui.ElementTransition{
			Duration: 260 * time.Millisecond,
			Ease:     ui.EaseOut,
			Colors:   true,
			Shadows:  true,
		},
		CardPose:      ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut},
		CardHoverLift: -2,
		SettingsEnter: ui.ElementTransition{
			Animation: &ui.Animation{
				Spring: ui.SpringOptions{
					Duration: 360 * time.Millisecond,
					Bounce:   0.25,
				},
			},
			Enter: &ui.Motion{X: 36, Opacity: 0},
		},
		ListMove: &ui.Snappy,
		SwitchMs: 140 * time.Millisecond,
	}

	snappyMotion = Motion{
		Color: ui.ElementTransition{
			Colors:   true,
			Duration: 70 * time.Millisecond,
		},
		Card: ui.ElementTransition{
			Duration: 120 * time.Millisecond,
			Ease:     ui.EaseOut,
			Colors:   true,
			Shadows:  true,
		},
		CardPose:      ui.Animation{Duration: 90 * time.Millisecond, Ease: ui.EaseOut},
		CardHoverLift: -1.5,
		SettingsEnter: ui.ElementTransition{
			Animation: &ui.Animation{
				Duration: 150 * time.Millisecond,
				Ease:     ui.EaseOut,
			},
			Enter: &ui.Motion{X: 16, Opacity: 0},
		},
		ListMove: &ui.Animation{Spring: ui.SpringOptions{Stiffness: 1200, Damping: 70}},
		SwitchMs: 80 * time.Millisecond,
	}

	smoothMotion = Motion{
		Color: ui.ElementTransition{
			Colors:   true,
			Duration: 160 * time.Millisecond,
		},
		Card: ui.ElementTransition{
			Duration: 280 * time.Millisecond,
			Ease:     ui.EaseOut,
			Colors:   true,
			Shadows:  true,
		},
		CardPose:      ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.EaseOut},
		CardHoverLift: -2,
		SettingsEnter: ui.ElementTransition{
			Animation: &ui.Animation{
				Spring: ui.SpringOptions{
					Duration: 320 * time.Millisecond,
					Bounce:   0.10,
				},
			},
			Enter: &ui.Motion{X: 28, Opacity: 0},
		},
		ListMove: &ui.Animation{Spring: ui.SpringOptions{Stiffness: 700, Damping: 48}},
		SwitchMs: 160 * time.Millisecond,
	}

	bouncyMotion = Motion{
		Color: ui.ElementTransition{
			Colors:   true,
			Duration: 180 * time.Millisecond,
		},
		Card: ui.ElementTransition{
			Duration: 320 * time.Millisecond,
			Ease:     ui.EaseOut,
			Colors:   true,
			Shadows:  true,
		},
		CardPose: ui.Animation{
			Spring: ui.SpringOptions{
				Duration: 320 * time.Millisecond,
				Bounce:   0.30,
			},
		},
		CardHoverLift: -3,
		SettingsEnter: ui.ElementTransition{
			Animation: &ui.Animation{
				Spring: ui.SpringOptions{
					Duration: 400 * time.Millisecond,
					Bounce:   0.32,
				},
			},
			Enter: &ui.Motion{X: 42, Opacity: 0},
		},
		ListMove: &ui.Animation{Spring: ui.SpringOptions{Stiffness: 380, Damping: 31}},
		SwitchMs: 180 * time.Millisecond,
	}
)

func withHoverLift(m Motion, lift float32) Motion {
	m.CardHoverLift = lift
	return m
}

func mixPreservingAlpha(base, target ui.Color, ratio float32) ui.Color {
	if ratio <= 0 {
		return base
	}
	mixed := ui.RGB(base.R, base.G, base.B).Mix(ui.RGB(target.R, target.G, target.B), min(1, ratio))
	mixed.A = base.A
	return mixed
}

func scaleColorAlpha(c ui.Color, factor float32) ui.Color {
	if factor <= 0 {
		return ui.Transparent
	}
	if factor >= 1 {
		return c
	}
	return c.Alpha(float32(c.A) / 255 * factor)
}

func mixBorder(t *ui.Theme, accentMix, fallbackMutedMix float32) ui.Color {
	if accentMix > 0 {
		return mixPreservingAlpha(t.Border, t.Accent, accentMix)
	}
	return mixPreservingAlpha(t.Border, t.TextMuted, fallbackMutedMix)
}

// CardActionStyle defines layout, geometry, and state color tokens for the card action button bar.
type CardActionStyle struct {
	Gap              float32
	Radius           float32
	Pill             bool
	IconSize         float32
	BorderWidth      float32
	GhostRest        bool
	RestBgMix        float32
	RestBorderAlpha  float32
	RestIconMix      float32
	HoverBgAccentMix float32
	HoverBorderMix   float32
	DangerHover      bool
}

// DefaultCardActionStyle holds the baseline MyTieZ card action button bar tokens.
var DefaultCardActionStyle = CardActionStyle{
	Gap:             4,
	Pill:            true,
	IconSize:        13,
	BorderWidth:     1,
	RestBorderAlpha: 1,
	RestIconMix:     0.55,
	DangerHover:     true,
}

// RadiusFor returns the corner radius for a card action button of the given size.
func (s CardActionStyle) RadiusFor(size float32) float32 {
	if s.Pill {
		return size / 2
	}
	return s.Radius
}

// Colors computes background, border, and foreground colors for a card action button state.
func (s CardActionStyle) Colors(t *ui.Theme, active, hovered, pressed, danger bool) (bg, border, fg ui.Color) {
	if active {
		switch {
		case pressed:
			bg = t.AccentPressed
		case hovered:
			bg = t.AccentHover
		default:
			bg = t.Accent
		}
		return bg, bg, t.AccentText
	}
	if pressed {
		bg = mixPreservingAlpha(t.SurfacePressed, t.Accent, s.HoverBgAccentMix)
		border = mixBorder(t, s.HoverBorderMix, 0.45)
		fg = t.Text
		if danger && s.DangerHover {
			fg = t.Danger
		}
		return bg, border, fg
	}
	if hovered {
		bg = mixPreservingAlpha(t.SurfaceHover, t.Accent, s.HoverBgAccentMix)
		border = mixBorder(t, s.HoverBorderMix, 0.35)
		fg = t.Text
		if danger && s.DangerHover {
			fg = t.Danger
		}
		return bg, border, fg
	}
	if s.GhostRest {
		bg = ui.Transparent
	} else {
		bg = mixPreservingAlpha(t.Surface, t.Accent, s.RestBgMix)
	}
	border = scaleColorAlpha(t.Border, s.RestBorderAlpha)
	fg = t.Text.Mix(t.TextMuted, s.RestIconMix)
	return bg, border, fg
}

// ScrollbarStyle defines geometry and light/dark color derivation tokens for scrollbars.
type ScrollbarStyle struct {
	TrackWidth       float32
	ThumbWidth       float32
	Radius           float32
	Square           bool
	Flush            bool
	MinLength        float32
	TrackAlphaLight  float32
	TrackAlphaDark   float32
	ThumbAlphaLight  float32
	ThumbAlphaDark   float32
	HoverAlphaLight  float32
	HoverAlphaDark   float32
	ActiveAlphaLight float32
	ActiveAlphaDark  float32
	AccentMix        float32
	ActiveAccentMix  float32
	TrackAccentMix   float32
}

// DefaultScrollbarStyle holds the baseline MyTieZ scrollbar tokens.
var DefaultScrollbarStyle = ScrollbarStyle{
	TrackWidth:       10,
	ThumbWidth:       5,
	MinLength:        28,
	ThumbAlphaLight:  0.22,
	ThumbAlphaDark:   0.26,
	HoverAlphaLight:  0.40,
	HoverAlphaDark:   0.46,
	ActiveAlphaLight: 0.60,
	ActiveAlphaDark:  0.66,
	ActiveAccentMix:  0.35,
}

// ResolveFor resolves s against t's palette and dark/light state into a ui.ScrollbarStyle.
func (s ScrollbarStyle) ResolveFor(t *ui.Theme) ui.ScrollbarStyle {
	if t == nil {
		return ui.ScrollbarStyle{}
	}
	thumbAlpha, hoverAlpha, activeAlpha, trackAlpha := s.ThumbAlphaLight, s.HoverAlphaLight, s.ActiveAlphaLight, s.TrackAlphaLight
	if t.Dark {
		thumbAlpha, hoverAlpha, activeAlpha, trackAlpha = s.ThumbAlphaDark, s.HoverAlphaDark, s.ActiveAlphaDark, s.TrackAlphaDark
	}
	base := ui.RGB(t.Text.R, t.Text.G, t.Text.B)
	accent := ui.RGB(t.Accent.R, t.Accent.G, t.Accent.B)

	thumbCol := base
	if s.AccentMix > 0 {
		thumbCol = base.Mix(accent, min(1, s.AccentMix))
	}
	hoverCol := base
	if s.AccentMix > 0 {
		hoverCol = base.Mix(accent, min(1, s.AccentMix+0.12))
	}
	activeCol := base
	if activeMix := max(s.AccentMix, s.ActiveAccentMix); activeMix > 0 {
		activeCol = base.Mix(accent, min(1, activeMix))
	}

	var trackCol ui.Color
	if trackAlpha > 0 {
		trackBase := ui.RGB(t.Border.R, t.Border.G, t.Border.B)
		if s.TrackAccentMix > 0 {
			trackBase = trackBase.Mix(accent, min(1, s.TrackAccentMix))
		}
		trackCol = trackBase.Alpha(trackAlpha)
	}

	return ui.ScrollbarStyle{
		TrackWidth: s.TrackWidth,
		ThumbWidth: s.ThumbWidth,
		Radius:     s.Radius,
		Square:     s.Square,
		Flush:      s.Flush,
		MinLength:  s.MinLength,
		Track:      trackCol,
		Thumb:      thumbCol.Alpha(thumbAlpha),
		Hover:      hoverCol.Alpha(hoverAlpha),
		Active:     activeCol.Alpha(activeAlpha),
	}
}

// ApplyScrollbar writes the resolved scrollbar tokens onto t.
func ApplyScrollbar(t *ui.Theme, s ScrollbarStyle) {
	if t == nil {
		return
	}
	resolved := s.ResolveFor(t)
	t.Scrollbar = resolved.Thumb
	t.ScrollbarWidth = resolved.ThumbWidth
	t.ScrollbarStyle = resolved
}

// SwitchStyle defines geometry, border, track, and knob tokens for settings switches.
type SwitchStyle struct {
	Width            float32
	Height           float32
	Radius           float32
	Pill             bool
	KnobInset        float32
	KnobRadius       float32
	BorderWidth      float32
	OffBorderAlpha   float32
	OffAccentMix     float32
	OffAlphaDark     float32
	KnobShadowAlpha  float32
	KnobUseAccentInk bool
}

// DefaultSwitchStyle holds the baseline MyTieZ settings switch tokens.
var DefaultSwitchStyle = SwitchStyle{
	Width:            46,
	Height:           25,
	Pill:             true,
	KnobInset:        3,
	OffAccentMix:     0.08,
	OffAlphaDark:     0.18,
	KnobShadowAlpha:  0.16,
	KnobUseAccentInk: true,
}

// TrackRadiusFor returns the corner radius for the switch track.
func (s SwitchStyle) TrackRadiusFor() float32 {
	if s.Pill {
		return s.Height / 2
	}
	return s.Radius
}

// KnobRadiusFor returns the corner radius for a switch knob of diameter d.
func (s SwitchStyle) KnobRadiusFor(d float32) float32 {
	if s.Pill {
		return d / 2
	}
	if s.KnobRadius > 0 {
		return s.KnobRadius
	}
	return max(1, s.Radius-s.KnobInset)
}

// TrackColors computes the animated track background and optional border colors.
func (s SwitchStyle) TrackColors(t *ui.Theme, pos float32, hovered bool) (bg, border ui.Color) {
	offBg := t.Border.Mix(t.Accent, s.OffAccentMix)
	if t.Dark {
		if s.OffAlphaDark > 0 {
			offBg = t.Text.Alpha(s.OffAlphaDark)
		} else {
			offBg = t.SurfacePressed.Mix(t.Accent, s.OffAccentMix)
		}
	}
	onBg := t.Accent
	if hovered {
		onBg = t.AccentHover
	}
	if pos > 0 {
		bg = offBg.Mix(onBg, pos)
	} else {
		bg = offBg
	}
	if s.BorderWidth > 0 {
		offBorder := scaleColorAlpha(t.Border, s.OffBorderAlpha)
		if pos > 0 {
			border = offBorder.Mix(onBg, pos)
		} else {
			border = offBorder
		}
	}
	return bg, border
}

// KnobColor returns the animated knob fill color.
func (s SwitchStyle) KnobColor(t *ui.Theme, pos float32) ui.Color {
	offKnob := ui.RGB(255, 255, 255)
	onKnob := offKnob
	if s.KnobUseAccentInk {
		onKnob = t.AccentText
	}
	if pos <= 0 {
		return offKnob
	}
	if pos >= 1 {
		return onKnob
	}
	return offKnob.Mix(onKnob, pos)
}

// ScrollTopStyle defines geometry, surface, border, and shadow tokens for the floating back-to-top button.
type ScrollTopStyle struct {
	Size                float32
	Radius              float32
	Pill                bool
	IconSize            float32
	BorderWidth         float32
	RestBgAccentMix     float32
	RestBorderAlpha     float32
	RestBorderAccentMix float32
	ShadowAlphaLight    float32
	ShadowAlphaDark     float32
	ShadowBlur          float32
	ShadowOffsetY       float32
}

// DefaultScrollTopStyle holds the baseline MyTieZ back-to-top button tokens.
var DefaultScrollTopStyle = ScrollTopStyle{
	Size:             34,
	Pill:             true,
	IconSize:         16,
	BorderWidth:      1,
	RestBorderAlpha:  1,
	ShadowAlphaLight: 0.12,
	ShadowAlphaDark:  0.32,
	ShadowBlur:       12,
	ShadowOffsetY:    4,
}

// RadiusFor returns the corner radius for the back-to-top button.
func (s ScrollTopStyle) RadiusFor() float32 {
	if s.Pill {
		return s.Size / 2
	}
	return s.Radius
}

// Colors computes background, border, and foreground icon colors for the button state.
func (s ScrollTopStyle) Colors(t *ui.Theme, restSurface ui.Color, hovered, pressed bool) (bg, border, fg ui.Color) {
	if pressed {
		return t.AccentPressed, t.AccentPressed, t.AccentText
	}
	if hovered {
		return t.Accent, t.Accent, t.AccentText
	}
	bg = mixPreservingAlpha(restSurface, t.Accent, s.RestBgAccentMix)
	border = scaleColorAlpha(mixBorder(t, s.RestBorderAccentMix, 0), s.RestBorderAlpha)
	return bg, border, t.Text
}

// OrderBadgeStyle defines geometry and state colors for multi-select checkboxes and paste queue order badges.
type OrderBadgeStyle struct {
	Size                 float32
	Radius               float32
	Pill                 bool
	BorderWidth          float32
	FontSize             float32
	UncheckedBgMix       float32
	UncheckedBorderAlpha float32
	QueuedBgAlpha        float32
	QueuedBorderAlpha    float32
}

// DefaultOrderBadgeStyle holds the baseline MyTieZ multi-select checkbox / order badge tokens.
var DefaultOrderBadgeStyle = OrderBadgeStyle{
	Size:                 18,
	Pill:                 true,
	BorderWidth:          1,
	FontSize:             10.5,
	UncheckedBorderAlpha: 1,
	QueuedBgAlpha:        0.16,
	QueuedBorderAlpha:    0.45,
}

// RadiusFor returns the corner radius for the order badge.
func (s OrderBadgeStyle) RadiusFor() float32 {
	if s.Pill {
		return s.Size / 2
	}
	return s.Radius
}

// Colors computes background, border, and text colors for the badge state.
func (s OrderBadgeStyle) Colors(t *ui.Theme, pos int, highlighted bool) (bg, border, fg ui.Color) {
	if highlighted {
		return t.Accent, t.Accent, t.AccentText
	}
	if pos > 0 {
		return t.Accent.Alpha(s.QueuedBgAlpha), t.Accent.Alpha(s.QueuedBorderAlpha), t.Accent
	}
	bg = mixPreservingAlpha(t.SurfaceHover, t.Accent, s.UncheckedBgMix)
	border = scaleColorAlpha(t.Border, s.UncheckedBorderAlpha)
	return bg, border, t.TextMuted
}

// TagStyle defines geometry, typography, color derivation, and shadow tokens for tag chips.
type TagStyle struct {
	Radius                float32
	Pill                  bool
	PadX                  float32
	PadY                  float32
	Gap                   float32
	BorderWidth           float32
	AppliedBorderWidth    float32
	SuggestionBorderAlpha float32
	FontSize              float32
	WideFontSize          float32
	FontWeight            int
	AppliedFontWeight     int
	Saturation            float64
	LightnessLight        float64
	LightnessDark         float64
	AccentMix             float32
	RestBgMixLight        float32
	RestBgAlphaDark       float32
	HoverBgAlphaDark      float32
	RestTextMixDark       float32
	HoverTextMixDark      float32
	AppliedMixLight       float32
	AppliedHoverMixLight  float32
	AppliedMixDark        float32
	AppliedHoverMixDark   float32
	ShadowAlphaLight      float32
	ShadowHoverAlphaLight float32
	ShadowAlphaDark       float32
	ShadowHoverAlphaDark  float32
	ShadowBlur            float32
	ShadowHoverBlur       float32
	ShadowOffsetY         float32
	ShadowHoverOffsetY    float32
}

// DefaultTagStyle holds the baseline MyTieZ tag chip tokens.
var DefaultTagStyle = TagStyle{
	Pill:                  true,
	PadX:                  10,
	PadY:                  3,
	Gap:                   4,
	BorderWidth:           1.25,
	AppliedBorderWidth:    1.75,
	SuggestionBorderAlpha: 0.55,
	FontSize:              10.5,
	WideFontSize:          11,
	FontWeight:            600,
	AppliedFontWeight:     700,
	Saturation:            0.76,
	LightnessLight:        0.56,
	LightnessDark:         0.60,
	RestBgMixLight:        0.25,
	RestBgAlphaDark:       0.65,
	HoverBgAlphaDark:      0.75,
	RestTextMixDark:       0.07,
	HoverTextMixDark:      0.14,
	AppliedMixLight:       0.20,
	AppliedHoverMixLight:  0.28,
	AppliedMixDark:        0.32,
	AppliedHoverMixDark:   0.42,
	ShadowAlphaLight:      0.08,
	ShadowHoverAlphaLight: 0.14,
	ShadowAlphaDark:       0.20,
	ShadowHoverAlphaDark:  0.28,
	ShadowBlur:            8,
	ShadowHoverBlur:       13,
	ShadowOffsetY:         2,
	ShadowHoverOffsetY:    4,
}

func hslToColor(hDeg, s, l float64) ui.Color {
	h := math.Mod(hDeg, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	clampByte := func(v float64) uint8 {
		n := math.Round((v + m) * 255)
		if n < 0 {
			return 0
		}
		if n > 255 {
			return 255
		}
		return uint8(n)
	}
	return ui.RGB(clampByte(r), clampByte(g), clampByte(b))
}

func tagHue(tag string) float64 {
	var hash int32
	for _, r := range tag {
		if r >= 0x10000 {
			r1, r2 := utf16.EncodeRune(r)
			hash = int32(r1) + ((hash << 5) - hash)
			hash = int32(r2) + ((hash << 5) - hash)
		} else {
			hash = int32(r) + ((hash << 5) - hash)
		}
	}
	// 连续色相映射，跳过偏浅/刺眼的黄色区间 [38°, 74°)
	const yellowStart, yellowSpan = 38.0, 36.0
	hue := math.Mod(math.Abs(float64(hash)*137.508+float64(hash>>3)), 360.0-yellowSpan)
	if hue >= yellowStart {
		hue += yellowSpan
	}
	return hue
}

// RadiusFor returns the corner radius for a tag chip.
func (s TagStyle) RadiusFor() float32 {
	if s.Pill {
		return RadiusPill
	}
	return s.Radius
}

// AccentColor computes the theme-harmonized accent border color for tag.
func (s TagStyle) AccentColor(t *ui.Theme, tag string) ui.Color {
	lightness := s.LightnessLight
	if t != nil && t.Dark {
		lightness = s.LightnessDark
	}
	col := hslToColor(tagHue(tag), s.Saturation, lightness)
	if s.AccentMix > 0 && t != nil {
		col = col.Mix(ui.RGB(t.Accent.R, t.Accent.G, t.Accent.B), min(1, s.AccentMix))
	}
	return col
}

// Colors computes background, foreground, border, and shadow tokens for a resting or hovered tag chip.
func (s TagStyle) Colors(t *ui.Theme, tag string, hovered bool) (bg, fg, border ui.Color, shadowAlpha, shadowBlur, shadowY float32) {
	border = s.AccentColor(t, tag)
	fg = t.Text
	if t.Dark {
		base := Over(t.Surface, t.Background)
		if hovered {
			bg = base.Mix(t.Text, s.HoverTextMixDark).Alpha(s.HoverBgAlphaDark)
			return bg, fg, border, s.ShadowHoverAlphaDark, s.ShadowHoverBlur, s.ShadowHoverOffsetY
		}
		bg = base.Mix(t.Text, s.RestTextMixDark).Alpha(s.RestBgAlphaDark)
		return bg, fg, border, s.ShadowAlphaDark, s.ShadowBlur, s.ShadowOffsetY
	}
	if hovered {
		bg = t.SurfaceHover
		return bg, fg, border, s.ShadowHoverAlphaLight, s.ShadowHoverBlur, s.ShadowHoverOffsetY
	}
	bg = t.Surface.Mix(t.Border, s.RestBgMixLight)
	return bg, fg, border, s.ShadowAlphaLight, s.ShadowBlur, s.ShadowOffsetY
}

// AppliedColors computes background, foreground, border, and shadow tokens for an applied tag chip.
func (s TagStyle) AppliedColors(t *ui.Theme, tag string, hovered bool) (bg, fg, border ui.Color, shadowAlpha, shadowBlur, shadowY float32) {
	border = s.AccentColor(t, tag)
	fg = t.Text
	base := Over(t.Surface, t.Background)
	if t.Dark {
		mixRatio := s.AppliedMixDark
		sa := (s.ShadowAlphaDark + s.ShadowHoverAlphaDark) * 0.5
		if hovered {
			mixRatio = s.AppliedHoverMixDark
			sa = s.ShadowHoverAlphaDark
		}
		bg = base.Mix(border, mixRatio)
		return bg, fg, border, sa, (s.ShadowBlur + s.ShadowHoverBlur) * 0.5, (s.ShadowOffsetY + s.ShadowHoverOffsetY) * 0.5
	}
	mixRatio := s.AppliedMixLight
	sa := (s.ShadowAlphaLight + s.ShadowHoverAlphaLight) * 0.5
	if hovered {
		mixRatio = s.AppliedHoverMixLight
		sa = s.ShadowHoverAlphaLight
	}
	bg = base.Mix(border, mixRatio)
	return bg, fg, border, sa, (s.ShadowBlur + s.ShadowHoverBlur) * 0.5, (s.ShadowOffsetY + s.ShadowHoverOffsetY) * 0.5
}

const (
	// MaxEffectLayers caps the number of declarative effect layers per theme to bound frame work.
	MaxEffectLayers = 32
	// MaxEffectAlpha caps decorative ground/overlay alpha so text and cards stay legible.
	MaxEffectAlpha float32 = 0.60
)

// GroundEffect identifies a built-in static background effect preset for a theme.
type GroundEffect uint8

const (
	GroundNone GroundEffect = iota
	GroundCyberpunk
	GroundSakura
	GroundWarmVignette
	GroundGold
	GroundMochiSparkles
)

// EffectKind identifies a declarative static canvas effect primitive.
type EffectKind string

const (
	EffectGradient  EffectKind = "gradient"
	EffectGrid      EffectKind = "grid"
	EffectScanlines EffectKind = "scanlines"
	EffectRect      EffectKind = "rect"
	EffectBracket   EffectKind = "bracket"
	EffectPetal     EffectKind = "petal"
	EffectSparkle   EffectKind = "sparkle"
)

// EffectStage selects whether a layer paints in the background ground pass or foreground overlay pass.
type EffectStage string

const (
	EffectStageGround  EffectStage = "ground"
	EffectStageOverlay EffectStage = "overlay"
)

// EffectAnchor specifies which corner of the canvas a layer's (x, y) offset is anchored to.
type EffectAnchor string

const (
	EffectAnchorTopLeft     EffectAnchor = "top-left"
	EffectAnchorTopRight    EffectAnchor = "top-right"
	EffectAnchorBottomLeft  EffectAnchor = "bottom-left"
	EffectAnchorBottomRight EffectAnchor = "bottom-right"
)

// EffectDim represents a dimension or offset in DIPs (e.g. 16 or "16px") or container ratio (e.g. "55%").
type EffectDim struct {
	Set      bool
	Relative bool
	Value    float32
}

// PxDim creates a fixed DIP EffectDim.
func PxDim(v float32) EffectDim {
	return EffectDim{Set: true, Value: v}
}

// RelDim creates a container-relative ratio EffectDim (0..1 for 0%..100%).
func RelDim(ratio float32) EffectDim {
	return EffectDim{Set: true, Relative: true, Value: ratio}
}

// IsZero reports whether d was omitted.
func (d EffectDim) IsZero() bool {
	return !d.Set
}

// Resolve evaluates d against axis in DIPs, returning 0 if unset.
func (d EffectDim) Resolve(axis float32) float32 {
	if !d.Set {
		return 0
	}
	if d.Relative {
		return axis * d.Value
	}
	return d.Value
}

// ResolveOr evaluates d against axis in DIPs, returning fallback if unset.
func (d EffectDim) ResolveOr(axis, fallback float32) float32 {
	if !d.Set {
		return fallback
	}
	return d.Resolve(axis)
}

// MarshalJSON encodes relative dimensions as percentage strings and pixel dimensions as numbers.
func (d EffectDim) MarshalJSON() ([]byte, error) {
	if !d.Set {
		return []byte("0"), nil
	}
	if d.Relative {
		pct := math.Round(float64(d.Value)*100*1000) / 1000
		return json.Marshal(fmt.Sprintf("%g%%", pct))
	}
	return json.Marshal(float64(math.Round(float64(d.Value)*1000) / 1000))
}

// UnmarshalJSON decodes a numeric DIP value or a CSS length/percentage string (e.g. "55%", "16px").
func (d *EffectDim) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*d = EffectDim{}
		return nil
	}
	if strings.HasPrefix(trimmed, `"`) {
		var raw string
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
		raw = strings.ToLower(strings.TrimSpace(raw))
		if pctStr, ok := strings.CutSuffix(raw, "%"); ok {
			v, err := strconv.ParseFloat(strings.TrimSpace(pctStr), 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("invalid percentage dimension %q", raw)
			}
			*d = EffectDim{Set: true, Relative: true, Value: float32(v / 100)}
			return nil
		}
		v, ok := parseCSSLengthAllowNeg(raw)
		if !ok {
			return fmt.Errorf("invalid dimension %q", raw)
		}
		*d = EffectDim{Set: true, Value: v}
		return nil
	}
	var num float64
	if err := json.Unmarshal(data, &num); err != nil {
		return err
	}
	if math.IsNaN(num) || math.IsInf(num, 0) {
		return fmt.Errorf("invalid numeric dimension %q", trimmed)
	}
	*d = EffectDim{Set: true, Value: float32(num)}
	return nil
}

func parseCSSLengthAllowNeg(s string) (float32, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return 0, false
	}
	unit := float64(1)
	for _, u := range []string{"rem", "em"} {
		if strings.HasSuffix(s, u) {
			s = strings.TrimSuffix(s, u)
			unit = 16
			break
		}
	}
	s = strings.TrimSuffix(s, "px")
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return float32(v * unit), true
}

// EffectLayer defines a single declarative static canvas primitive for ground or overlay rendering.
type EffectLayer struct {
	Type          EffectKind   `json:"type"`
	Stage         EffectStage  `json:"stage,omitempty"`
	Scheme        string       `json:"scheme,omitempty"`
	Anchor        EffectAnchor `json:"anchor,omitempty"`
	X             EffectDim    `json:"x,omitzero"`
	Y             EffectDim    `json:"y,omitzero"`
	W             EffectDim    `json:"w,omitzero"`
	H             EffectDim    `json:"h,omitzero"`
	Color         string       `json:"color,omitempty"`
	From          string       `json:"from,omitempty"`
	To            string       `json:"to,omitempty"`
	Alpha         float32      `json:"alpha,omitempty"`
	AlphaDark     float32      `json:"alpha_dark,omitempty"`
	FromAlpha     float32      `json:"from_alpha,omitempty"`
	FromAlphaDark float32      `json:"from_alpha_dark,omitempty"`
	ToAlpha       float32      `json:"to_alpha,omitempty"`
	ToAlphaDark   float32      `json:"to_alpha_dark,omitempty"`
	Angle         *float32     `json:"angle,omitempty"`
	Step          float32      `json:"step,omitempty"`
	Thickness     float32      `json:"thickness,omitempty"`
	Arm           float32      `json:"arm,omitempty"`
	Radius        float32      `json:"radius,omitempty"`
	RX            float32      `json:"rx,omitempty"`
	RY            float32      `json:"ry,omitempty"`
}

func (l EffectLayer) effectiveStage() EffectStage {
	if l.Stage != "" {
		return l.Stage
	}
	if l.Type == EffectScanlines {
		return EffectStageOverlay
	}
	return EffectStageGround
}

func cloneEffectLayers(layers []EffectLayer) []EffectLayer {
	if len(layers) == 0 {
		return nil
	}
	out := make([]EffectLayer, len(layers))
	for i, l := range layers {
		if l.Angle != nil {
			a := *l.Angle
			l.Angle = &a
		}
		out[i] = l
	}
	return out
}

// Effects declares static, zero-polling canvas ground and overlay decorations for a theme.
type Effects struct {
	Ground    GroundEffect
	Scanlines bool
	Layers    []EffectLayer
}

// HasGround reports whether any background ground effect is enabled.
func (e Effects) HasGround() bool {
	if e.Ground != GroundNone {
		return true
	}
	for _, l := range e.Layers {
		if l.effectiveStage() == EffectStageGround {
			return true
		}
	}
	return false
}

// HasOverlay reports whether a foreground overlay effect is enabled.
func (e Effects) HasOverlay() bool {
	if e.Scanlines {
		return true
	}
	for _, l := range e.Layers {
		if l.effectiveStage() == EffectStageOverlay {
			return true
		}
	}
	return false
}

// BackdropPreset defines vibrancy and translucent surface parameters for a window backdrop theme.
type BackdropPreset struct {
	Vibrancy          mygo.Vibrancy
	IsMica            bool
	RootOverlayDark   float32
	RootOverlayLight  float32
	SurfaceDark       float32
	SurfaceLight      float32
	SurfaceHoverDark  float32
	SurfaceHoverLight float32
	SurfacePressDark  float32
	SurfacePressLight float32
	BorderDark        float32
	BorderLight       float32
}

// Kind returns the manifest backdrop name ("mica" or "acrylic") for b, or "" if empty.
func (b *BackdropPreset) Kind() string {
	if b == nil {
		return ""
	}
	if b.IsMica || b.Vibrancy == mygo.VibrancyMica {
		return "mica"
	}
	if b.Vibrancy == mygo.VibrancyAcrylic {
		return "acrylic"
	}
	return ""
}

// Preset defines a complete theme bundle including light/dark palettes, metrics, motion, control styles, scrollbar, backdrop, and effects.
type Preset struct {
	ID             string
	Version        string
	Author         string
	Description    string
	Builtin        bool
	Light          *ui.Theme
	Dark           *ui.Theme
	Metrics        Metrics
	Motion         Motion
	CardActions    CardActionStyle
	Scrollbar      ScrollbarStyle
	Switch         SwitchStyle
	ScrollTop      ScrollTopStyle
	OrderBadge     OrderBadgeStyle
	Tags           TagStyle
	Backdrop       *BackdropPreset
	Effects        Effects
	SurfaceOpacity float32
	Font           string
	Name           func(locales.Messages) string
	Keywords       string
}

// ThemeFor returns the light or dark *ui.Theme for this preset.
func (p Preset) ThemeFor(dark bool) *ui.Theme {
	if dark {
		return p.Dark
	}
	return p.Light
}

// UsesVibrancy reports whether this theme uses OS-level DWM vibrancy (Mica or Acrylic).
func (p Preset) UsesVibrancy() bool {
	return p.Backdrop != nil
}

// Vibrancy returns the mygo.Vibrancy mode required by this theme.
func (p Preset) Vibrancy() mygo.Vibrancy {
	if p.Backdrop != nil {
		return p.Backdrop.Vibrancy
	}
	return mygo.VibrancyNone
}
