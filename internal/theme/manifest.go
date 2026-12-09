package theme

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"mytiez/internal/store"
	"mytiez/locales"

	"github.com/egoist/mygo/ui"
)

// ThemeFonts declares font-family lists for a theme manifest (matching MixMusic).
type ThemeFonts struct {
	Body    string `json:"body,omitempty"`
	Display string `json:"display,omitempty"`
}

// ThemeEffects declares optional built-in ground/scanlines presets and/or declarative static effect layers.
type ThemeEffects struct {
	Ground    string        `json:"ground,omitempty"`
	Scanlines bool          `json:"scanlines,omitempty"`
	Layers    []EffectLayer `json:"layers,omitempty"`
}

// ThemeManifest defines the unified theme.json format shared by built-in and imported themes.
type ThemeManifest struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Version         string            `json:"version,omitempty"`
	Author          string            `json:"author,omitempty"`
	Description     string            `json:"description,omitempty"`
	Scheme          string            `json:"scheme,omitempty"`
	Backdrop        string            `json:"backdrop,omitempty"`
	BackdropOptions *BackdropOptions  `json:"backdrop_options,omitempty"`
	PillControls    *bool             `json:"pill_controls,omitempty"`
	Chrome          *ChromeStyle      `json:"chrome,omitempty"`
	Card            *CardStyle        `json:"card,omitempty"`
	CardActions     *CardActionPatch  `json:"card_actions,omitempty"`
	Tags            *TagStylePatch    `json:"tags,omitempty"`
	Scrollbar       *ScrollbarPatch   `json:"scrollbar,omitempty"`
	Effects         *ThemeEffects     `json:"effects,omitempty"`
	Colors          map[string]string `json:"colors,omitempty"`
	Light           map[string]string `json:"light,omitempty"`
	Dark            map[string]string `json:"dark,omitempty"`
	Fonts           ThemeFonts        `json:"fonts,omitempty"`
	Radius          string            `json:"radius,omitempty"`
	SurfaceOpacity  float32           `json:"surface_opacity,omitempty"`
}

var themeIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// ParseThemeManifest decodes and validates a theme.json payload.
// It supports both MyTieZ dual-mode ("light"/"dark") manifests and MixMusic single-mode ("scheme"+"colors") manifests.
func ParseThemeManifest(data []byte) (ThemeManifest, error) {
	var m ThemeManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return ThemeManifest{}, fmt.Errorf("theme.json: %w", err)
	}
	m.ID = strings.ToLower(strings.TrimSpace(m.ID))
	m.Name = strings.TrimSpace(m.Name)
	m.Version = strings.TrimSpace(m.Version)
	m.Author = strings.TrimSpace(m.Author)
	m.Description = strings.TrimSpace(m.Description)
	m.Scheme = strings.ToLower(strings.TrimSpace(m.Scheme))
	m.Backdrop = strings.ToLower(strings.TrimSpace(m.Backdrop))
	m.Radius = strings.TrimSpace(m.Radius)
	m.Fonts.Body = strings.TrimSpace(m.Fonts.Body)
	m.Fonts.Display = strings.TrimSpace(m.Fonts.Display)

	if m.Name == "" {
		if m.ID != "" {
			m.Name = m.ID
		} else {
			return ThemeManifest{}, errors.New("theme.json: name is required")
		}
	}
	if m.ID != "" && !themeIDRe.MatchString(m.ID) {
		return ThemeManifest{}, fmt.Errorf("theme.json: invalid id %q (use lowercase letters, digits, and dashes)", m.ID)
	}
	if m.Scheme != "" && m.Scheme != "light" && m.Scheme != "dark" {
		return ThemeManifest{}, fmt.Errorf("theme.json: scheme must be \"light\" or \"dark\", got %q", m.Scheme)
	}
	if m.Backdrop != "" && m.Backdrop != "mica" && m.Backdrop != "acrylic" {
		return ThemeManifest{}, fmt.Errorf("theme.json: backdrop must be \"mica\" or \"acrylic\", got %q", m.Backdrop)
	}
	if len(m.Colors) == 0 && len(m.Light) == 0 && len(m.Dark) == 0 {
		return ThemeManifest{}, errors.New("theme.json: colors (or light/dark) map is required")
	}

	if err := validatePaletteMap("colors", m.Colors); err != nil {
		return ThemeManifest{}, err
	}
	if err := validatePaletteMap("light", m.Light); err != nil {
		return ThemeManifest{}, err
	}
	if err := validatePaletteMap("dark", m.Dark); err != nil {
		return ThemeManifest{}, err
	}
	if m.BackdropOptions != nil {
		if m.Backdrop == "" {
			return ThemeManifest{}, errors.New("theme.json: backdrop_options requires backdrop to be \"mica\" or \"acrylic\"")
		}
		if err := validateBackdropOptions(m.BackdropOptions); err != nil {
			return ThemeManifest{}, err
		}
	}
	if m.Chrome != nil {
		if err := validateChromeStyle(m.Chrome); err != nil {
			return ThemeManifest{}, err
		}
	}
	if m.Card != nil {
		if err := validateAndNormalizeCardStyle(m.Card); err != nil {
			return ThemeManifest{}, err
		}
	}
	if m.CardActions != nil {
		if err := validateCardActionPatch(m.CardActions); err != nil {
			return ThemeManifest{}, err
		}
	}
	if m.Tags != nil {
		if err := validateTagStylePatch(m.Tags); err != nil {
			return ThemeManifest{}, err
		}
	}
	if m.Scrollbar != nil {
		if err := validateScrollbarPatch(m.Scrollbar); err != nil {
			return ThemeManifest{}, err
		}
	}
	if m.Effects != nil {
		if err := validateAndNormalizeEffects(m.Effects); err != nil {
			return ThemeManifest{}, err
		}
	}

	if m.Radius != "" {
		if _, ok := parseCSSLength(m.Radius); !ok {
			return ThemeManifest{}, fmt.Errorf("theme.json: invalid radius %q (expected e.g. \"14px\")", m.Radius)
		}
	}
	if m.SurfaceOpacity < 0 {
		m.SurfaceOpacity = 0
	} else if m.SurfaceOpacity > 1 {
		m.SurfaceOpacity = 1
	}
	return m, nil
}

func validatePaletteMap(section string, cols map[string]string) error {
	if len(cols) == 0 {
		return nil
	}
	for _, req := range []string{"bg", "surface", "text", "accent"} {
		v, ok := cols[req]
		if !ok || strings.TrimSpace(v) == "" {
			return fmt.Errorf("theme.json: %s.%s is required", section, req)
		}
		if _, valid := parseManifestColor(v); !valid {
			return fmt.Errorf("theme.json: invalid color %s.%s = %q", section, req, v)
		}
	}
	for _, opt := range []string{
		"surface-hover", "surface-2", "surface-pressed", "surface-3",
		"border", "text-muted", "accent-hover", "accent-pressed", "accent-text", "danger",
	} {
		if v := strings.TrimSpace(cols[opt]); v != "" {
			if _, valid := parseManifestColor(v); !valid {
				return fmt.Errorf("theme.json: invalid color %s.%s = %q", section, opt, v)
			}
		}
	}
	return nil
}

// MarshalThemeManifest encodes m as indented UTF-8 JSON.
func MarshalThemeManifest(m ThemeManifest) ([]byte, error) {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// ManifestFromPreset exports any Preset (with optional active user overrides) into the unified ThemeManifest format.
func ManifestFromPreset(p Preset, name string, opts ResolveOptions, cardRadius float32) ThemeManifest {
	if strings.TrimSpace(name) == "" {
		name = p.ID
	}
	light := ResolvePreset(p, ResolveOptions{
		ColorMode:       "light",
		AccentColor:     opts.AccentColor,
		BackgroundColor: opts.BackgroundColor,
		SurfaceColor:    opts.SurfaceColor,
		SurfaceOpacity:  opts.SurfaceOpacity,
		BorderColor:     opts.BorderColor,
		TextColor:       opts.TextColor,
		FontFamily:      opts.FontFamily,
	})
	dark := ResolvePreset(p, ResolveOptions{
		ColorMode:       "dark",
		AccentColor:     opts.AccentColor,
		BackgroundColor: opts.BackgroundColor,
		SurfaceColor:    opts.SurfaceColor,
		SurfaceOpacity:  opts.SurfaceOpacity,
		BorderColor:     opts.BorderColor,
		TextColor:       opts.TextColor,
		FontFamily:      opts.FontFamily,
	})

	scheme := "light"
	if p.Dark != nil && p.Light != nil && p.Light == p.Dark && p.Dark.Dark {
		scheme = "dark"
	} else if p.ID == "cyberpunk" || p.ID == "gold" || p.ID == "terminal" {
		scheme = "dark"
	}

	radiusCard := p.Metrics.RadiusCard
	if cardRadius > 0 {
		radiusCard = min(cardRadius, 32)
	}
	fontBody := p.Font
	if strings.TrimSpace(opts.FontFamily) != "" {
		fontBody = strings.TrimSpace(opts.FontFamily)
	}
	opacity := p.SurfaceOpacity
	if opts.SurfaceOpacity > 0 {
		opacity = max(float32(0.05), min(opts.SurfaceOpacity, 1))
	}

	ver := p.Version
	if ver == "" {
		ver = "1.0.0"
	}
	author := p.Author
	if author == "" {
		author = "MyTieZ"
	}

	var pillControls *bool
	if p.Metrics.PillControls != metricsFromRadius(radiusCard).PillControls {
		v := p.Metrics.PillControls
		pillControls = &v
	}

	m := ThemeManifest{
		ID:             p.ID,
		Name:           name,
		Version:        ver,
		Author:         author,
		Description:    p.Description,
		Scheme:         scheme,
		Backdrop:       p.Backdrop.Kind(),
		PillControls:   pillControls,
		Chrome:         cloneChromeStyle(p.Chrome),
		Card:           cloneCardStyle(p.Card),
		Effects:        manifestEffectsFromPreset(p.Effects),
		Fonts:          ThemeFonts{Body: fontBody},
		Radius:         fmt.Sprintf("%gpx", radiusCard),
		SurfaceOpacity: opacity,
	}
	if p.Controls != nil {
		m.BackdropOptions = cloneBackdropOptions(p.Controls.BackdropOptions)
		m.CardActions = cloneCardActionPatch(p.Controls.CardActions)
		m.Tags = cloneTagStylePatch(p.Controls.Tags)
		m.Scrollbar = cloneScrollbarPatch(p.Controls.Scrollbar)
	}
	if !p.Builtin && p.Light == p.Dark && p.Light != nil {
		m.Colors = themeToColorMap(light)
		return m
	}
	m.Light = themeToColorMap(light)
	m.Dark = themeToColorMap(dark)
	return m
}

func themeToColorMap(t *ui.Theme) map[string]string {
	if t == nil {
		return nil
	}
	return map[string]string{
		"bg":              formatManifestColor(t.Background),
		"surface":         formatManifestColor(t.Surface),
		"surface-hover":   formatManifestColor(t.SurfaceHover),
		"surface-pressed": formatManifestColor(t.SurfacePressed),
		"border":          formatManifestColor(t.Border),
		"text":            formatManifestColor(t.Text),
		"text-muted":      formatManifestColor(t.TextMuted),
		"accent":          formatManifestColor(t.Accent),
		"danger":          formatManifestColor(t.Danger),
	}
}

func formatManifestColor(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	alpha := math.Round(float64(c.A)/255*1000) / 1000
	return fmt.Sprintf("rgba(%d, %d, %d, %g)", c.R, c.G, c.B, alpha)
}

// PresetFromManifest converts a validated ThemeManifest into a usable Preset.
func PresetFromManifest(m ThemeManifest, builtin bool) Preset {
	metrics := DefaultMetrics
	if r, ok := parseCSSLength(m.Radius); ok && r > 0 {
		metrics = metricsFromRadius(r)
	}
	if m.PillControls != nil {
		metrics.PillControls = *m.PillControls
		if metrics.PillControls {
			metrics.HeaderBtnRadius = metrics.HeaderBtnSize / 2
		} else {
			metrics.HeaderBtnRadius = min(metrics.HeaderBtnSize/2, max(3, metrics.RadiusGroup-1))
		}
	}
	font := firstFontFamily(m.Fonts.Body)
	if font == "" {
		font = firstFontFamily(m.Fonts.Display)
	}

	cardActions := DefaultCardActionStyle
	scrollbar := DefaultScrollbarStyle
	switchStyle := DefaultSwitchStyle
	scrollTop := DefaultScrollTopStyle
	orderBadge := DefaultOrderBadgeStyle
	tags := DefaultTagStyle
	if metrics.RadiusCard <= 6 {
		r := max(float32(2), metrics.RadiusMicro)
		cardActions.Pill, cardActions.Radius = false, r
		switchStyle.Pill, switchStyle.Radius, switchStyle.KnobRadius = false, r+1, max(1.5, r-1)
		scrollTop.Pill, scrollTop.Radius = false, r+2
		orderBadge.Pill, orderBadge.Radius = false, r
		tags.Pill, tags.Radius = false, r
		tags.ShadowAlphaLight, tags.ShadowHoverAlphaLight = 0, 0
		tags.ShadowAlphaDark, tags.ShadowHoverAlphaDark = 0, 0
		tags.ShadowBlur, tags.ShadowHoverBlur = 0, 0
	} else if !metrics.PillControls && metrics.RadiusCard < 16 {
		cardActions.Pill, cardActions.Radius = false, max(4, metrics.RadiusMicro+1)
		scrollTop.Pill, scrollTop.Radius = false, max(6, metrics.RadiusGroup)
		orderBadge.Pill, orderBadge.Radius = false, max(4, metrics.RadiusMicro)
		tags.Pill, tags.Radius = false, max(4, metrics.RadiusMicro)
	}
	if m.PillControls != nil {
		pill := *m.PillControls
		cardActions.Pill = pill
		switchStyle.Pill = pill
		scrollTop.Pill = pill
		orderBadge.Pill = pill
		tags.Pill = pill
		if !pill {
			if cardActions.Radius <= 0 {
				cardActions.Radius = max(4, metrics.RadiusMicro+1)
			}
			if switchStyle.Radius <= 0 {
				switchStyle.Radius = max(4, metrics.RadiusMicro+2)
				switchStyle.KnobRadius = max(2, switchStyle.Radius-2)
			}
			if scrollTop.Radius <= 0 {
				scrollTop.Radius = max(6, metrics.RadiusGroup)
			}
			if orderBadge.Radius <= 0 {
				orderBadge.Radius = max(4, metrics.RadiusMicro)
			}
			if tags.Radius <= 0 {
				tags.Radius = max(4, metrics.RadiusMicro)
			}
		}
	}
	applyCardActionPatch(&cardActions, m.CardActions)
	applyTagStylePatch(&tags, m.Tags)
	applyScrollbarPatch(&scrollbar, m.Scrollbar)

	var lightTheme, darkTheme *ui.Theme
	switch {
	case len(m.Light) > 0 || len(m.Dark) > 0:
		lightMap := m.Light
		if len(lightMap) == 0 {
			lightMap = m.Colors
		}
		if len(lightMap) == 0 {
			lightMap = m.Dark
		}
		darkMap := m.Dark
		if len(darkMap) == 0 {
			darkMap = m.Colors
		}
		if len(darkMap) == 0 {
			darkMap = m.Light
		}
		lightTheme = buildThemeFromColorMap(false, lightMap, metrics, font)
		darkTheme = buildThemeFromColorMap(true, darkMap, metrics, font)
	default:
		isDark := m.Scheme == "dark"
		if m.Scheme == "" {
			if bg, ok := parseManifestColor(m.Colors["bg"]); ok {
				isDark = Luminance(bg) <= 0.179
			}
		}
		single := buildThemeFromColorMap(isDark, m.Colors, metrics, font)
		lightTheme = single
		darkTheme = single
	}

	if m.SurfaceOpacity > 0 {
		ApplySurfaceOpacity(lightTheme, m.SurfaceOpacity)
		if darkTheme != lightTheme {
			ApplySurfaceOpacity(darkTheme, m.SurfaceOpacity)
		}
	}
	ApplyScrollbar(lightTheme, scrollbar)
	if darkTheme != lightTheme {
		ApplyScrollbar(darkTheme, scrollbar)
	}

	cardStyle := cloneCardStyle(m.Card)
	chromeStyle := cloneChromeStyle(m.Chrome)
	motion := defaultMotion
	if cardStyle != nil && cardStyle.HoverLift != nil {
		motion.CardHoverLift = *cardStyle.HoverLift
	}
	backdrop := backdropPresetFor(m.Backdrop)
	applyBackdropOptions(backdrop, m.BackdropOptions)
	var controls *ControlOverrides
	if m.BackdropOptions != nil || m.CardActions != nil || m.Tags != nil || m.Scrollbar != nil {
		controls = &ControlOverrides{
			BackdropOptions: cloneBackdropOptions(m.BackdropOptions),
			CardActions:     cloneCardActionPatch(m.CardActions),
			Tags:            cloneTagStylePatch(m.Tags),
			Scrollbar:       cloneScrollbarPatch(m.Scrollbar),
		}
	}

	displayName := m.Name
	return Preset{
		ID:             m.ID,
		Version:        m.Version,
		Author:         m.Author,
		Description:    m.Description,
		Builtin:        builtin,
		Light:          lightTheme,
		Dark:           darkTheme,
		Metrics:        metrics,
		Motion:         motion,
		Card:           cardStyle,
		Chrome:         chromeStyle,
		Controls:       controls,
		CardActions:    cardActions,
		Scrollbar:      scrollbar,
		Switch:         switchStyle,
		ScrollTop:      scrollTop,
		OrderBadge:     orderBadge,
		Tags:           tags,
		Backdrop:       backdrop,
		Effects:        effectsFromManifest(m.Effects),
		SurfaceOpacity: m.SurfaceOpacity,
		Font:           font,
		Name:           func(locales.Messages) string { return displayName },
		Keywords:       strings.ToLower(m.ID + " " + m.Name + " " + m.Author),
	}
}

func metricsFromRadius(r float32) Metrics {
	m := DefaultMetrics
	m.RadiusCard = max(2, min(r, 32))
	m.RadiusControl = max(2, float32(math.Round(float64(m.RadiusCard)*0.78)))
	m.RadiusGroup = max(2, float32(math.Round(float64(m.RadiusCard)*0.65)))
	m.RadiusMicro = max(2, float32(math.Round(float64(m.RadiusCard)*0.35)))
	m.PillControls = m.RadiusCard >= 20
	if m.PillControls {
		m.HeaderBtnRadius = m.HeaderBtnSize / 2
	}
	return m
}

func buildThemeFromColorMap(dark bool, cols map[string]string, m Metrics, font string) *ui.Theme {
	var t *ui.Theme
	if dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Dark = dark

	getCol := func(keys ...string) (ui.Color, bool) {
		for _, k := range keys {
			if raw := strings.TrimSpace(cols[k]); raw != "" {
				if c, ok := parseManifestColor(raw); ok {
					return c, true
				}
			}
		}
		return ui.Color{}, false
	}

	if c, ok := getCol("bg"); ok {
		t.Background = ui.RGB(c.R, c.G, c.B)
	}
	if c, ok := getCol("surface"); ok {
		ApplySurface(t, c)
		t.Surface = c
	}
	if c, ok := getCol("surface-hover", "surface-2"); ok {
		t.SurfaceHover = c
	}
	if c, ok := getCol("surface-pressed", "surface-3"); ok {
		t.SurfacePressed = c
	}
	if c, ok := getCol("border"); ok {
		t.Border = c
	} else {
		if dark {
			t.Border = ui.RGBA(255, 255, 255, 0.16)
		} else {
			t.Border = ui.RGBA(0, 0, 0, 0.12)
		}
	}
	if c, ok := getCol("text"); ok {
		ApplyText(t, c)
	}
	if c, ok := getCol("text-muted"); ok {
		t.TextMuted = c
	}
	if c, ok := getCol("accent"); ok {
		ApplyAccent(t, c, dark)
	}
	if c, ok := getCol("accent-hover"); ok {
		t.AccentHover = c
	}
	if c, ok := getCol("accent-pressed"); ok {
		t.AccentPressed = c
	}
	if c, ok := getCol("accent-text"); ok {
		t.AccentText = c
	}
	if c, ok := getCol("danger"); ok {
		t.Danger = c
	} else if dark {
		t.Danger = ui.Hex("#f87171")
	} else {
		t.Danger = ui.Hex("#c42b1c")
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

func firstFontFamily(stack string) string {
	for _, part := range strings.Split(stack, ",") {
		name := strings.Trim(strings.TrimSpace(part), `"'`)
		switch strings.ToLower(name) {
		case "", "system-ui", "sans-serif", "serif", "monospace", "ui-monospace", "ui-sans-serif", "ui-serif":
			continue
		default:
			return name
		}
	}
	return ""
}

func parseCSSLength(s string) (float32, bool) {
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
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 32)
	if err != nil || v < 0 {
		return 0, false
	}
	return float32(v * unit), true
}

func parseManifestColor(s string) (ui.Color, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "transparent" {
		return ui.Transparent, true
	}
	if hex, ok := strings.CutPrefix(s, "#"); ok {
		return parseHexColor(hex)
	}
	name, args, ok := strings.Cut(s, "(")
	if !ok || !strings.HasSuffix(args, ")") {
		return ui.Color{}, false
	}
	name = strings.TrimSpace(name)
	if name != "rgb" && name != "rgba" {
		return ui.Color{}, false
	}
	inner := strings.TrimSuffix(args, ")")
	mainPart, slashPart, hasSlash := strings.Cut(inner, "/")
	parts := strings.FieldsFunc(mainPart, func(r rune) bool { return r == ',' || r == ' ' })
	alpha := 1.0
	if hasSlash {
		aVal, pct, okA := parseCSSNum(slashPart)
		if !okA {
			return ui.Color{}, false
		}
		if pct {
			aVal /= 100
		}
		alpha = max(0, min(1, aVal))
	} else if len(parts) == 4 {
		aVal, pct, okA := parseCSSNum(parts[3])
		if !okA {
			return ui.Color{}, false
		}
		if pct {
			aVal /= 100
		}
		alpha = max(0, min(1, aVal))
		parts = parts[:3]
	}
	if len(parts) != 3 {
		return ui.Color{}, false
	}
	var rgb [3]uint8
	for i, p := range parts {
		v, pct, okN := parseCSSNum(p)
		if !okN {
			return ui.Color{}, false
		}
		if pct {
			v *= 255.0 / 100
		}
		rgb[i] = uint8(math.Round(max(0, min(255, v))))
	}
	return ui.RGBA(rgb[0], rgb[1], rgb[2], float32(alpha)), true
}

func parseHexColor(hex string) (ui.Color, bool) {
	switch len(hex) {
	case 3, 4:
		var expanded []byte
		for _, c := range hex {
			expanded = append(expanded, byte(c), byte(c))
		}
		hex = string(expanded)
	case 6, 8:
	default:
		return ui.Color{}, false
	}
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return ui.Color{}, false
	}
	if len(hex) == 6 {
		v = v<<8 | 0xff
	}
	return ui.Color{
		R: uint8(v >> 24),
		G: uint8(v >> 16),
		B: uint8(v >> 8),
		A: uint8(v),
	}, true
}

func parseCSSNum(s string) (val float64, pct bool, ok bool) {
	s = strings.TrimSpace(s)
	if trimmed, hasPct := strings.CutSuffix(s, "%"); hasPct {
		s = trimmed
		pct = true
	}
	val, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, false, false
	}
	return val, pct, true
}

// LoadCustomThemes scans dir (<dataDir>/themes) for user theme manifests laid out as <id>/theme.json or <id>.json.
func LoadCustomThemes(dir string) []Preset {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	seen := make(map[string]bool, len(store.BuiltinThemeIDs)+len(entries))
	for _, id := range store.BuiltinThemeIDs {
		seen[id] = true
	}
	var out []Preset
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		var raw []byte
		var readErr error
		if e.IsDir() {
			raw, readErr = os.ReadFile(filepath.Join(dir, name, "theme.json"))
		} else if strings.HasSuffix(strings.ToLower(name), ".json") {
			raw, readErr = os.ReadFile(filepath.Join(dir, name))
		} else {
			continue
		}
		if readErr != nil {
			continue
		}
		m, parseErr := ParseThemeManifest(raw)
		if parseErr != nil {
			continue
		}
		if m.ID == "" {
			if e.IsDir() {
				m.ID = sanitizeThemeID(name)
			} else {
				m.ID = sanitizeThemeID(strings.TrimSuffix(name, filepath.Ext(name)))
			}
		}
		if m.ID == "" || seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		out = append(out, PresetFromManifest(m, false))
	}
	slices.SortFunc(out, func(a, b Preset) int {
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

// SaveCustomTheme writes m into dir/<id>/theme.json, assigning a unique non-builtin ID if needed.
func SaveCustomTheme(dir string, m ThemeManifest, existingCustom []Preset) (ThemeManifest, error) {
	if strings.TrimSpace(dir) == "" {
		return ThemeManifest{}, errors.New("themes directory unavailable")
	}
	baseID := sanitizeThemeID(m.ID)
	if baseID == "" {
		baseID = sanitizeThemeID(m.Name)
	}
	if baseID == "" {
		baseID = "custom-theme"
	}
	taken := make(map[string]bool, len(store.BuiltinThemeIDs)+len(existingCustom))
	for _, id := range store.BuiltinThemeIDs {
		taken[id] = true
	}
	// If baseID is a built-in ID, allocate a custom slug so built-in presets are never shadowed.
	id := baseID
	if taken[id] {
		id = baseID + "-custom"
		for suffix := 2; customDirExists(dir, id); suffix++ {
			id = fmt.Sprintf("%s-custom-%d", baseID, suffix)
		}
	}
	m.ID = id
	data, err := MarshalThemeManifest(m)
	if err != nil {
		return ThemeManifest{}, err
	}
	targetDir := filepath.Join(dir, id)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return ThemeManifest{}, err
	}
	if err := os.WriteFile(filepath.Join(targetDir, "theme.json"), data, 0o644); err != nil {
		return ThemeManifest{}, err
	}
	return m, nil
}

// DeleteCustomTheme removes the user theme directory dir/<id>.
func DeleteCustomTheme(dir, id string) error {
	id = strings.ToLower(strings.TrimSpace(id))
	if dir == "" || !themeIDRe.MatchString(id) || slices.Contains(store.BuiltinThemeIDs, id) {
		return errors.New("cannot remove built-in or invalid theme")
	}
	_ = os.Remove(filepath.Join(dir, id+".json"))
	return os.RemoveAll(filepath.Join(dir, id))
}

func customDirExists(dir, id string) bool {
	_, err := os.Stat(filepath.Join(dir, id, "theme.json"))
	return err == nil
}

func sanitizeThemeID(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	prevDash := false
	for _, r := range raw {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case (r == '-' || r == '_' || r == ' ') && b.Len() > 0 && !prevDash:
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 48 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

func loadBuiltinManifest(fsys fs.FS, id string) ThemeManifest {
	raw, err := fs.ReadFile(fsys, path.Join("themes", id, "theme.json"))
	if err != nil {
		panic(fmt.Sprintf("missing builtin theme %q: %v", id, err))
	}
	m, err := ParseThemeManifest(raw)
	if err != nil {
		panic(fmt.Sprintf("invalid builtin theme %q: %v", id, err))
	}
	return m
}

func validateAndNormalizeEffects(e *ThemeEffects) error {
	e.Ground = strings.ToLower(strings.TrimSpace(e.Ground))
	if _, ok := parseGroundEffect(e.Ground); !ok {
		return fmt.Errorf("theme.json: unknown effects.ground %q", e.Ground)
	}
	if len(e.Layers) > MaxEffectLayers {
		return fmt.Errorf("theme.json: effects.layers exceeds maximum of %d layers (got %d)", MaxEffectLayers, len(e.Layers))
	}
	for i := range e.Layers {
		if err := validateAndNormalizeEffectLayer(i, &e.Layers[i]); err != nil {
			return err
		}
	}
	return nil
}

func validateAndNormalizeEffectLayer(idx int, l *EffectLayer) error {
	l.Type = EffectKind(strings.ToLower(strings.TrimSpace(string(l.Type))))
	l.Stage = EffectStage(strings.ToLower(strings.TrimSpace(string(l.Stage))))
	l.Scheme = strings.ToLower(strings.TrimSpace(l.Scheme))
	l.Anchor = EffectAnchor(strings.ToLower(strings.TrimSpace(string(l.Anchor))))
	l.Color = strings.TrimSpace(l.Color)
	l.From = strings.TrimSpace(l.From)
	l.To = strings.TrimSpace(l.To)

	switch l.Type {
	case EffectGradient, EffectRadial, EffectGrid, EffectScanlines, EffectRect, EffectBracket, EffectPetal, EffectSparkle:
	default:
		return fmt.Errorf("theme.json: effects.layers[%d]: unknown type %q", idx, l.Type)
	}
	switch l.Stage {
	case "", EffectStageGround, EffectStageOverlay:
	default:
		return fmt.Errorf("theme.json: effects.layers[%d]: invalid stage %q", idx, l.Stage)
	}
	switch l.Scheme {
	case "", "light", "dark":
	default:
		return fmt.Errorf("theme.json: effects.layers[%d]: invalid scheme %q", idx, l.Scheme)
	}
	switch l.Anchor {
	case "", EffectAnchorTopLeft, EffectAnchorTopRight, EffectAnchorBottomLeft, EffectAnchorBottomRight:
	default:
		return fmt.Errorf("theme.json: effects.layers[%d]: invalid anchor %q", idx, l.Anchor)
	}

	if err := validateEffectDim(idx, "x", l.X, false); err != nil {
		return err
	}
	if err := validateEffectDim(idx, "y", l.Y, false); err != nil {
		return err
	}
	if err := validateEffectDim(idx, "w", l.W, true); err != nil {
		return err
	}
	if err := validateEffectDim(idx, "h", l.H, true); err != nil {
		return err
	}

	for _, pair := range []struct {
		name string
		val  float32
	}{
		{"alpha", l.Alpha},
		{"alpha_dark", l.AlphaDark},
		{"from_alpha", l.FromAlpha},
		{"from_alpha_dark", l.FromAlphaDark},
		{"to_alpha", l.ToAlpha},
		{"to_alpha_dark", l.ToAlphaDark},
	} {
		if err := validateEffectAlpha(idx, pair.name, pair.val); err != nil {
			return err
		}
	}
	if l.Angle != nil && (math.IsNaN(float64(*l.Angle)) || math.IsInf(float64(*l.Angle), 0)) {
		return fmt.Errorf("theme.json: effects.layers[%d].angle is invalid", idx)
	}
	if err := validateEffectScalar(idx, "rotate", l.Rotate, -360, 360); err != nil {
		return err
	}
	if err := validateEffectScalar(idx, "thickness", l.Thickness, 0, 64); err != nil {
		return err
	}
	if err := validateEffectScalar(idx, "arm", l.Arm, 0, 512); err != nil {
		return err
	}
	maxRad := float32(512)
	if l.Type == EffectRadial {
		maxRad = 2048
	}
	if err := validateEffectScalar(idx, "radius", l.Radius, 0, maxRad); err != nil {
		return err
	}
	if err := validateEffectScalar(idx, "rx", l.RX, 0, 512); err != nil {
		return err
	}
	if err := validateEffectScalar(idx, "ry", l.RY, 0, 512); err != nil {
		return err
	}
	if l.Step != 0 {
		if err := validateEffectScalar(idx, "step", l.Step, 2, 512); err != nil {
			return err
		}
	}

	switch l.Type {
	case EffectGradient, EffectRadial:
		if l.From == "" && l.To == "" {
			if err := validateEffectColorSpec(idx, "color", l.Color, l.Scheme, l.Alpha, l.AlphaDark); err != nil {
				return err
			}
			return nil
		}
		if l.From == "" || l.To == "" {
			return fmt.Errorf("theme.json: effects.layers[%d]: gradient requires both from and to colors", idx)
		}
		if strings.EqualFold(l.From, "transparent") && strings.EqualFold(l.To, "transparent") {
			return fmt.Errorf("theme.json: effects.layers[%d]: gradient from and to cannot both be transparent", idx)
		}
		fromLA, fromDA := l.FromAlpha, l.FromAlphaDark
		if fromLA <= 0 {
			fromLA = l.Alpha
		}
		if fromDA <= 0 {
			fromDA = l.AlphaDark
		}
		toLA, toDA := l.ToAlpha, l.ToAlphaDark
		if toLA <= 0 {
			toLA = l.Alpha
		}
		if toDA <= 0 {
			toDA = l.AlphaDark
		}
		if err := validateEffectColorSpec(idx, "from", l.From, l.Scheme, fromLA, fromDA); err != nil {
			return err
		}
		if err := validateEffectColorSpec(idx, "to", l.To, l.Scheme, toLA, toDA); err != nil {
			return err
		}
	case EffectPetal:
		if (l.RX <= 0 || l.RY <= 0) && l.Radius <= 0 {
			return fmt.Errorf("theme.json: effects.layers[%d]: petal requires rx/ry or radius > 0", idx)
		}
		if err := validateEffectColorSpec(idx, "color", l.Color, l.Scheme, l.Alpha, l.AlphaDark); err != nil {
			return err
		}
	case EffectSparkle:
		if l.Radius <= 0 {
			return fmt.Errorf("theme.json: effects.layers[%d]: sparkle requires radius > 0", idx)
		}
		if err := validateEffectColorSpec(idx, "color", l.Color, l.Scheme, l.Alpha, l.AlphaDark); err != nil {
			return err
		}
	default:
		if err := validateEffectColorSpec(idx, "color", l.Color, l.Scheme, l.Alpha, l.AlphaDark); err != nil {
			return err
		}
	}
	return nil
}

func validateEffectDim(idx int, name string, d EffectDim, positive bool) error {
	if !d.Set {
		return nil
	}
	v := float64(d.Value)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("theme.json: effects.layers[%d].%s is invalid", idx, name)
	}
	if positive && v <= 0 {
		return fmt.Errorf("theme.json: effects.layers[%d].%s must be > 0", idx, name)
	}
	if !positive && v < 0 {
		return fmt.Errorf("theme.json: effects.layers[%d].%s must be >= 0", idx, name)
	}
	if d.Relative && v > 1 {
		return fmt.Errorf("theme.json: effects.layers[%d].%s percentage exceeds 100%%", idx, name)
	}
	if !d.Relative && v > 4096 {
		return fmt.Errorf("theme.json: effects.layers[%d].%s exceeds 4096px", idx, name)
	}
	return nil
}

func validateEffectAlpha(idx int, name string, a float32) error {
	if math.IsNaN(float64(a)) || math.IsInf(float64(a), 0) || a < 0 {
		return fmt.Errorf("theme.json: effects.layers[%d].%s must be >= 0", idx, name)
	}
	if a > MaxEffectAlpha {
		return fmt.Errorf("theme.json: effects.layers[%d].%s (%.3f) exceeds maximum %.2f", idx, name, a, MaxEffectAlpha)
	}
	return nil
}

func validateEffectScalar(idx int, name string, v, minV, maxV float32) error {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < minV || v > maxV {
		return fmt.Errorf("theme.json: effects.layers[%d].%s (%g) out of range [%g, %g]", idx, name, v, minV, maxV)
	}
	return nil
}

func validateEffectColorSpec(idx int, field, raw, scheme string, lightAlpha, darkAlpha float32) error {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if norm == "" {
		return fmt.Errorf("theme.json: effects.layers[%d].%s is required", idx, field)
	}
	if norm == "transparent" {
		return nil
	}

	var literalAlpha float32
	isToken := false
	switch norm {
	case "accent", "text", "text-muted", "border", "bg", "background", "surface":
		isToken = true
	default:
		col, ok := parseManifestColor(norm)
		if !ok {
			return fmt.Errorf("theme.json: effects.layers[%d].%s invalid color %q", idx, field, raw)
		}
		if col.A == 0 {
			return nil
		}
		literalAlpha = float32(col.A) / 255
	}

	checkActive := func(a float32, mode string) error {
		eff := a
		if eff <= 0 {
			if isToken {
				return fmt.Errorf("theme.json: effects.layers[%d].%s (%s) requires positive alpha for %s mode", idx, field, norm, mode)
			}
			eff = literalAlpha
		}
		if eff > MaxEffectAlpha {
			return fmt.Errorf("theme.json: effects.layers[%d].%s alpha (%.3f) exceeds maximum %.2f", idx, field, eff, MaxEffectAlpha)
		}
		return nil
	}

	if scheme != "dark" {
		if err := checkActive(lightAlpha, "light"); err != nil {
			return err
		}
	}
	if scheme != "light" {
		da := darkAlpha
		if da <= 0 {
			da = lightAlpha
		}
		if err := checkActive(da, "dark"); err != nil {
			return err
		}
	}
	return nil
}

func parseGroundEffect(name string) (GroundEffect, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "none":
		return GroundNone, true
	case "cyberpunk":
		return GroundCyberpunk, true
	case "sakura":
		return GroundSakura, true
	case "warm-vignette":
		return GroundWarmVignette, true
	case "gold":
		return GroundGold, true
	case "mochi-sparkles":
		return GroundMochiSparkles, true
	default:
		return GroundNone, false
	}
}

func groundEffectName(g GroundEffect) string {
	switch g {
	case GroundCyberpunk:
		return "cyberpunk"
	case GroundSakura:
		return "sakura"
	case GroundWarmVignette:
		return "warm-vignette"
	case GroundGold:
		return "gold"
	case GroundMochiSparkles:
		return "mochi-sparkles"
	default:
		return ""
	}
}

func manifestEffectsFromPreset(e Effects) *ThemeEffects {
	if !e.HasGround() && !e.HasOverlay() {
		return nil
	}
	return &ThemeEffects{
		Ground:    groundEffectName(e.Ground),
		Scanlines: e.Scanlines,
		Layers:    cloneEffectLayers(e.Layers),
	}
}

func effectsFromManifest(e *ThemeEffects) Effects {
	if e == nil {
		return Effects{}
	}
	ground, _ := parseGroundEffect(e.Ground)
	return Effects{
		Ground:    ground,
		Scanlines: e.Scanlines,
		Layers:    cloneEffectLayers(e.Layers),
	}
}

func validateAndNormalizeCardStyle(c *CardStyle) error {
	c.BorderStyle = strings.ToLower(strings.TrimSpace(c.BorderStyle))
	if c.BorderStyle != "" && c.BorderStyle != "solid" && c.BorderStyle != "dashed" {
		return fmt.Errorf("theme.json: card.border_style must be \"solid\" or \"dashed\", got %q", c.BorderStyle)
	}
	if c.BorderWidth != nil {
		if err := validateFloatRange("card.border_width", *c.BorderWidth, 0, 6); err != nil {
			return err
		}
	}
	for i, w := range c.BorderWidths {
		if err := validateFloatRange(fmt.Sprintf("card.border_widths[%d]", i), w, 0, 6); err != nil {
			return err
		}
	}
	if c.HoverLift != nil {
		if err := validateFloatRange("card.hover_lift", *c.HoverLift, -12, 4); err != nil {
			return err
		}
	}
	if c.Gradient != nil {
		if err := validateCardGradient("card.gradient", c.Gradient); err != nil {
			return err
		}
	}
	if c.BorderGradient != nil {
		if err := validateCardGradient("card.border_gradient", c.BorderGradient); err != nil {
			return err
		}
	}
	if c.Shadow != nil {
		if err := validateCardShadow("card.shadow", c.Shadow); err != nil {
			return err
		}
	}
	if c.InsetShadow != nil {
		if err := validateCardShadow("card.inset_shadow", c.InsetShadow); err != nil {
			return err
		}
	}
	return nil
}

func validateCardGradient(field string, g *CardGradient) error {
	g.From = strings.TrimSpace(g.From)
	g.To = strings.TrimSpace(g.To)
	if g.From == "" || g.To == "" {
		return fmt.Errorf("theme.json: %s requires both from and to colors", field)
	}
	if strings.EqualFold(g.From, "transparent") && strings.EqualFold(g.To, "transparent") {
		return fmt.Errorf("theme.json: %s from and to cannot both be transparent", field)
	}
	if err := validateCardColorSpec(field+".from", g.From); err != nil {
		return err
	}
	if err := validateCardColorSpec(field+".to", g.To); err != nil {
		return err
	}
	if math.IsNaN(float64(g.Angle)) || math.IsInf(float64(g.Angle), 0) {
		return fmt.Errorf("theme.json: %s.angle is invalid", field)
	}
	for _, pair := range []struct {
		name string
		val  float32
	}{
		{"alpha", g.Alpha},
		{"alpha_dark", g.AlphaDark},
		{"from_alpha", g.FromAlpha},
		{"from_alpha_dark", g.FromAlphaDark},
		{"to_alpha", g.ToAlpha},
		{"to_alpha_dark", g.ToAlphaDark},
	} {
		if err := validateFloatRange(field+"."+pair.name, pair.val, 0, 1); err != nil {
			return err
		}
	}
	return nil
}

func validateCardShadow(field string, s *CardShadow) error {
	s.Color = strings.TrimSpace(s.Color)
	if s.Color != "" {
		if err := validateCardColorSpec(field+".color", s.Color); err != nil {
			return err
		}
	}
	for _, item := range []struct {
		name     string
		val      float32
		min, max float32
	}{
		{"x", s.X, -24, 24},
		{"y", s.Y, -24, 24},
		{"blur", s.Blur, 0, 48},
		{"spread", s.Spread, -12, 24},
		{"alpha", s.Alpha, 0, 1},
		{"alpha_dark", s.AlphaDark, 0, 1},
		{"hover_alpha", s.HoverAlpha, 0, 1},
		{"hover_alpha_dark", s.HoverAlphaDark, 0, 1},
	} {
		if err := validateFloatRange(field+"."+item.name, item.val, item.min, item.max); err != nil {
			return err
		}
	}
	return nil
}

func validateCardColorSpec(field, raw string) error {
	norm := strings.ToLower(strings.TrimSpace(raw))
	switch norm {
	case "transparent", "accent", "text", "text-muted", "border", "bg", "background", "surface", "surface-hover", "surface-pressed":
		return nil
	default:
		if _, ok := parseManifestColor(norm); !ok {
			return fmt.Errorf("theme.json: %s invalid color %q", field, raw)
		}
		return nil
	}
}

func validateFloatRange(field string, v, minV, maxV float32) error {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < minV || v > maxV {
		return fmt.Errorf("theme.json: %s (%g) out of range [%g, %g]", field, v, minV, maxV)
	}
	return nil
}

func validateFloatPtr(field string, p *float32, minV, maxV float32) error {
	if p == nil {
		return nil
	}
	return validateFloatRange(field, *p, minV, maxV)
}

func validateChromeStyle(c *ChromeStyle) error {
	for _, item := range []struct {
		name     string
		val      float32
		min, max float32
	}{
		{"chrome.rest_bg_mix", c.RestBgMix, 0, 1},
		{"chrome.hover_bg_accent_mix", c.HoverBgAccentMix, 0, 1},
		{"chrome.hover_border_mix", c.HoverBorderMix, 0, 1},
	} {
		if err := validateFloatRange(item.name, item.val, item.min, item.max); err != nil {
			return err
		}
	}
	if err := validateFloatPtr("chrome.rest_border_alpha", c.RestBorderAlpha, 0, 1); err != nil {
		return err
	}
	if err := validateFloatPtr("chrome.border_width", c.BorderWidth, 0, 6); err != nil {
		return err
	}
	if c.BorderGradient != nil {
		if err := validateCardGradient("chrome.border_gradient", c.BorderGradient); err != nil {
			return err
		}
	}
	if c.InsetShadow != nil {
		if err := validateCardShadow("chrome.inset_shadow", c.InsetShadow); err != nil {
			return err
		}
	}
	if c.ActiveGlow != nil {
		if err := validateCardShadow("chrome.active_glow", c.ActiveGlow); err != nil {
			return err
		}
	}
	return nil
}

func validateBackdropOptions(b *BackdropOptions) error {
	for _, item := range []struct {
		name     string
		ptr      *float32
		min, max float32
	}{
		{"backdrop_options.root_overlay_light", b.RootOverlayLight, 0, 0.95},
		{"backdrop_options.root_overlay_dark", b.RootOverlayDark, 0, 0.95},
		{"backdrop_options.surface_light", b.SurfaceLight, 0.05, 1},
		{"backdrop_options.surface_dark", b.SurfaceDark, 0.05, 1},
		{"backdrop_options.border_light", b.BorderLight, 0, 1},
		{"backdrop_options.border_dark", b.BorderDark, 0, 1},
	} {
		if err := validateFloatPtr(item.name, item.ptr, item.min, item.max); err != nil {
			return err
		}
	}
	return nil
}

func validateCardActionPatch(p *CardActionPatch) error {
	for _, item := range []struct {
		name     string
		ptr      *float32
		min, max float32
	}{
		{"card_actions.radius", p.Radius, 0, 32},
		{"card_actions.rest_bg_mix", p.RestBgMix, 0, 1},
		{"card_actions.rest_border_alpha", p.RestBorderAlpha, 0, 1},
		{"card_actions.hover_bg_accent_mix", p.HoverBgAccentMix, 0, 1},
		{"card_actions.hover_border_mix", p.HoverBorderMix, 0, 1},
	} {
		if err := validateFloatPtr(item.name, item.ptr, item.min, item.max); err != nil {
			return err
		}
	}
	return nil
}

func validateTagStylePatch(p *TagStylePatch) error {
	if p.Saturation != nil {
		v := *p.Saturation
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			return fmt.Errorf("theme.json: tags.saturation (%g) out of range [0, 1]", v)
		}
	}
	for _, item := range []struct {
		name     string
		ptr      *float32
		min, max float32
	}{
		{"tags.radius", p.Radius, 0, 32},
		{"tags.accent_mix", p.AccentMix, 0, 1},
		{"tags.border_width", p.BorderWidth, 0.5, 4},
		{"tags.shadow_blur", p.ShadowBlur, 0, 24},
	} {
		if err := validateFloatPtr(item.name, item.ptr, item.min, item.max); err != nil {
			return err
		}
	}
	return nil
}

func validateScrollbarPatch(p *ScrollbarPatch) error {
	for _, item := range []struct {
		name     string
		ptr      *float32
		min, max float32
	}{
		{"scrollbar.thumb_width", p.ThumbWidth, 2, 16},
		{"scrollbar.track_width", p.TrackWidth, 4, 24},
		{"scrollbar.radius", p.Radius, 0, 16},
		{"scrollbar.accent_mix", p.AccentMix, 0, 1},
		{"scrollbar.track_alpha_light", p.TrackAlphaLight, 0, 0.5},
		{"scrollbar.track_alpha_dark", p.TrackAlphaDark, 0, 0.5},
	} {
		if err := validateFloatPtr(item.name, item.ptr, item.min, item.max); err != nil {
			return err
		}
	}
	return nil
}

func applyBackdropOptions(b *BackdropPreset, o *BackdropOptions) {
	if b == nil || o == nil {
		return
	}
	if o.RootOverlayLight != nil {
		b.RootOverlayLight = *o.RootOverlayLight
	}
	if o.RootOverlayDark != nil {
		b.RootOverlayDark = *o.RootOverlayDark
	}
	if o.SurfaceLight != nil {
		b.SurfaceLight = *o.SurfaceLight
		b.SurfaceHoverLight = min(1, b.SurfaceLight+0.12)
		b.SurfacePressLight = min(1, b.SurfaceLight+0.18)
	}
	if o.SurfaceDark != nil {
		b.SurfaceDark = *o.SurfaceDark
		b.SurfaceHoverDark = min(1, b.SurfaceDark+0.04)
		b.SurfacePressDark = min(1, b.SurfaceDark+0.08)
	}
	if o.BorderLight != nil {
		b.BorderLight = *o.BorderLight
	}
	if o.BorderDark != nil {
		b.BorderDark = *o.BorderDark
	}
}

func applyCardActionPatch(s *CardActionStyle, p *CardActionPatch) {
	if p == nil {
		return
	}
	if p.Pill != nil {
		s.Pill = *p.Pill
	}
	if p.Radius != nil {
		s.Radius = *p.Radius
	}
	if p.GhostRest != nil {
		s.GhostRest = *p.GhostRest
	}
	if p.RestBgMix != nil {
		s.RestBgMix = *p.RestBgMix
	}
	if p.RestBorderAlpha != nil {
		s.RestBorderAlpha = *p.RestBorderAlpha
	}
	if p.HoverBgAccentMix != nil {
		s.HoverBgAccentMix = *p.HoverBgAccentMix
	}
	if p.HoverBorderMix != nil {
		s.HoverBorderMix = *p.HoverBorderMix
	}
}

func applyTagStylePatch(s *TagStyle, p *TagStylePatch) {
	if p == nil {
		return
	}
	if p.Pill != nil {
		s.Pill = *p.Pill
	}
	if p.Radius != nil {
		s.Radius = *p.Radius
	}
	if p.Saturation != nil {
		s.Saturation = *p.Saturation
	}
	if p.AccentMix != nil {
		s.AccentMix = *p.AccentMix
	}
	if p.BorderWidth != nil {
		s.BorderWidth = *p.BorderWidth
		s.AppliedBorderWidth = *p.BorderWidth + 0.5
	}
	if p.ShadowBlur != nil {
		s.ShadowBlur = *p.ShadowBlur
		s.ShadowHoverBlur = *p.ShadowBlur * 1.5
		if *p.ShadowBlur == 0 {
			s.ShadowAlphaLight, s.ShadowHoverAlphaLight = 0, 0
			s.ShadowAlphaDark, s.ShadowHoverAlphaDark = 0, 0
		}
	}
}

func applyScrollbarPatch(s *ScrollbarStyle, p *ScrollbarPatch) {
	if p == nil {
		return
	}
	if p.ThumbWidth != nil {
		s.ThumbWidth = *p.ThumbWidth
		s.TrackWidth = max(s.TrackWidth, s.ThumbWidth)
	}
	if p.TrackWidth != nil {
		s.TrackWidth = max(s.ThumbWidth, *p.TrackWidth)
	}
	if p.Radius != nil {
		s.Radius = *p.Radius
	}
	if p.Square != nil {
		s.Square = *p.Square
	}
	if p.Flush != nil {
		s.Flush = *p.Flush
	}
	if p.AccentMix != nil {
		s.AccentMix = *p.AccentMix
		s.ActiveAccentMix = max(s.ActiveAccentMix, *p.AccentMix)
	}
	if p.TrackAlphaLight != nil {
		s.TrackAlphaLight = *p.TrackAlphaLight
	}
	if p.TrackAlphaDark != nil {
		s.TrackAlphaDark = *p.TrackAlphaDark
	}
}
