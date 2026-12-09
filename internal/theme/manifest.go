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

// ThemeManifest defines the unified theme.json format shared by built-in and imported themes.
type ThemeManifest struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Version        string            `json:"version,omitempty"`
	Author         string            `json:"author,omitempty"`
	Description    string            `json:"description,omitempty"`
	Scheme         string            `json:"scheme,omitempty"`
	Colors         map[string]string `json:"colors,omitempty"`
	Light          map[string]string `json:"light,omitempty"`
	Dark           map[string]string `json:"dark,omitempty"`
	Fonts          ThemeFonts        `json:"fonts,omitempty"`
	Radius         string            `json:"radius,omitempty"`
	SurfaceOpacity float32           `json:"surface_opacity,omitempty"`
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

	m := ThemeManifest{
		ID:             p.ID,
		Name:           name,
		Version:        ver,
		Author:         author,
		Description:    p.Description,
		Scheme:         scheme,
		Fonts:          ThemeFonts{Body: fontBody},
		Radius:         fmt.Sprintf("%gpx", radiusCard),
		SurfaceOpacity: opacity,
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
		Motion:         defaultMotion,
		CardActions:    cardActions,
		Scrollbar:      scrollbar,
		Switch:         switchStyle,
		ScrollTop:      scrollTop,
		OrderBadge:     orderBadge,
		Tags:           tags,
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
