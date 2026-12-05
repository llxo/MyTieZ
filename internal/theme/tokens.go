package theme

import (
	"time"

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

// GroundEffect identifies the mutually exclusive static background effect for a theme.
type GroundEffect uint8

const (
	GroundNone GroundEffect = iota
	GroundCyberpunk
	GroundSakura
	GroundWarmVignette
	GroundGold
	GroundMochiSparkles
)

// Effects declares static, zero-polling canvas ground and overlay decorations for a theme.
type Effects struct {
	Ground    GroundEffect
	Scanlines bool
}

// HasGround reports whether any background ground effect is enabled.
func (e Effects) HasGround() bool {
	return e.Ground != GroundNone
}

// HasOverlay reports whether a foreground overlay effect is enabled.
func (e Effects) HasOverlay() bool {
	return e.Scanlines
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

// Preset defines a complete theme bundle including light/dark palettes, metrics, motion, card actions, scrollbar, backdrop, and effects.
type Preset struct {
	ID             string
	Light          *ui.Theme
	Dark           *ui.Theme
	Metrics        Metrics
	Motion         Motion
	CardActions    CardActionStyle
	Scrollbar      ScrollbarStyle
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
