package theme

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"mytiez/locales"
)

func TestBuiltinThemesExportUniformManifestAndRoundTrip(t *testing.T) {
	msgs := locales.In("en")
	for _, p := range All {
		m := ManifestFromPreset(p, p.Name(msgs), ResolveOptions{}, 0)
		if m.ID != p.ID || m.Name == "" || len(m.Light) == 0 || len(m.Dark) == 0 || m.Radius == "" {
			t.Fatalf("preset %q exported incomplete manifest: %+v", p.ID, m)
		}
		raw, err := MarshalThemeManifest(m)
		if err != nil {
			t.Fatalf("MarshalThemeManifest(%s): %v", p.ID, err)
		}
		parsed, err := ParseThemeManifest(raw)
		if err != nil {
			t.Fatalf("ParseThemeManifest(%s): %v", p.ID, err)
		}
		rebuilt := PresetFromManifest(parsed, false)
		if rebuilt.Light == nil || rebuilt.Dark == nil {
			t.Fatalf("rebuilt preset %q missing Light or Dark theme", p.ID)
		}
		if rebuilt.Light.Background != p.Light.Background || rebuilt.Dark.Background != p.Dark.Background {
			t.Fatalf("rebuilt preset %q background mismatch: got (%+v, %+v) want (%+v, %+v)",
				p.ID, rebuilt.Light.Background, rebuilt.Dark.Background, p.Light.Background, p.Dark.Background)
		}
		if rebuilt.UsesVibrancy() != p.UsesVibrancy() || rebuilt.Vibrancy() != p.Vibrancy() {
			t.Fatalf("rebuilt preset %q vibrancy mismatch: got (%v, %v) want (%v, %v)",
				p.ID, rebuilt.UsesVibrancy(), rebuilt.Vibrancy(), p.UsesVibrancy(), p.Vibrancy())
		}
		if rebuilt.Effects.HasGround() != p.Effects.HasGround() || rebuilt.Effects.HasOverlay() != p.Effects.HasOverlay() {
			t.Fatalf("rebuilt preset %q effects flags mismatch: got (ground=%v, overlay=%v) want (ground=%v, overlay=%v)",
				p.ID, rebuilt.Effects.HasGround(), rebuilt.Effects.HasOverlay(), p.Effects.HasGround(), p.Effects.HasOverlay())
		}
		if !reflect.DeepEqual(rebuilt.Effects, p.Effects) {
			t.Fatalf("rebuilt preset %q effects mismatch:\ngot:  %+v\nwant: %+v", p.ID, rebuilt.Effects, p.Effects)
		}
		if !reflect.DeepEqual(rebuilt.Card, p.Card) {
			t.Fatalf("rebuilt preset %q card mismatch:\ngot:  %+v\nwant: %+v", p.ID, rebuilt.Card, p.Card)
		}
		if !reflect.DeepEqual(rebuilt.Chrome, p.Chrome) {
			t.Fatalf("rebuilt preset %q chrome mismatch:\ngot:  %+v\nwant: %+v", p.ID, rebuilt.Chrome, p.Chrome)
		}
	}
}

func TestParseMixMusicSingleModeManifest(t *testing.T) {
	// Direct MixMusic community theme.json payload with rgba(), surface-2/3, and extra keys.
	raw := []byte(`{
		"id": "paper-mint",
		"name": "Paper Mint",
		"version": "1.0.0",
		"author": "MixMusic community",
		"description": "A quiet light theme.",
		"scheme": "light",
		"colors": {
			"bg": "#f3f7f5",
			"surface": "#ffffff",
			"surface-2": "#e8f0ec",
			"surface-3": "#d7e4dd",
			"border": "rgba(30, 50, 42, 0.12)",
			"text": "#1d2a25",
			"text-muted": "#55665e",
			"accent": "#0c7a5d",
			"accent-text": "#ffffff",
			"danger": "#c4383e",
			"tile-1": "#0c7a5d"
		},
		"fonts": {
			"body": "'Segoe UI', system-ui, sans-serif"
		},
		"radius": "12px",
		"options": [],
		"files": ["theme.json"]
	}`)

	m, err := ParseThemeManifest(raw)
	if err != nil {
		t.Fatalf("ParseThemeManifest(paper-mint): %v", err)
	}
	p := PresetFromManifest(m, false)
	if p.Builtin || p.ID != "paper-mint" || p.Font != "Segoe UI" || p.Metrics.RadiusCard != 12 {
		t.Fatalf("unexpected preset from MixMusic manifest: %+v", p)
	}
	if p.Light != p.Dark || p.Light.Dark {
		t.Fatalf("expected single-mode light theme to stay light across modes")
	}
	if p.Light.SurfaceHover.R != 0xe8 || p.Light.Border.A == 255 {
		t.Fatalf("expected surface-2 and rgba border applied, hover=%+v border=%+v", p.Light.SurfaceHover, p.Light.Border)
	}
}

func TestCustomThemeSaveLoadAndDelete(t *testing.T) {
	dir := t.TempDir()
	// Importing a manifest whose ID collides with built-in "sakura" must allocate a custom slug.
	sakuraExport := ManifestFromPreset(ByID("sakura"), "My Sakura", ResolveOptions{AccentColor: "#7c3aed"}, 0)
	saved, err := SaveCustomTheme(dir, sakuraExport, nil)
	if err != nil {
		t.Fatalf("SaveCustomTheme: %v", err)
	}
	if saved.ID != "sakura-custom" {
		t.Fatalf("expected collision-safe id sakura-custom, got %q", saved.ID)
	}

	loaded := LoadCustomThemes(dir)
	if len(loaded) != 1 || loaded[0].ID != "sakura-custom" || loaded[0].Builtin {
		t.Fatalf("unexpected LoadCustomThemes result: %+v", loaded)
	}
	if loaded[0].Light.Accent.R != 0x7c || loaded[0].Light.Accent.G != 0x3a || loaded[0].Light.Accent.B != 0xed {
		t.Fatalf("expected exported accent #7c3aed preserved, got %+v", loaded[0].Light.Accent)
	}

	// Second import of built-in "sakura" gets "sakura-custom-2".
	saved2, err := SaveCustomTheme(dir, sakuraExport, loaded)
	if err != nil {
		t.Fatalf("SaveCustomTheme second: %v", err)
	}
	if saved2.ID != "sakura-custom-2" {
		t.Fatalf("expected sakura-custom-2, got %q", saved2.ID)
	}

	if err := DeleteCustomTheme(dir, "sakura-custom"); err != nil {
		t.Fatalf("DeleteCustomTheme: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sakura-custom")); !os.IsNotExist(err) {
		t.Fatalf("expected sakura-custom directory removed, err=%v", err)
	}
	if err := DeleteCustomTheme(dir, "sakura"); err == nil {
		t.Fatalf("expected deleting built-in theme to fail")
	}
}

func TestParseThemeManifestRejectsInvalid(t *testing.T) {
	cases := []string{
		`{`,
		`{"id":"bad id!","name":"X","colors":{"bg":"#000","surface":"#111","text":"#fff","accent":"#0f0"}}`,
		`{"id":"empty","name":"Empty"}`,
		`{"id":"missing-accent","name":"X","colors":{"bg":"#000","surface":"#111","text":"#fff"}}`,
		`{"id":"bad-color","name":"X","colors":{"bg":"notacolor","surface":"#111","text":"#fff","accent":"#0f0"}}`,
		`{"id":"bad-scheme","name":"X","scheme":"sepia","colors":{"bg":"#000","surface":"#111","text":"#fff","accent":"#0f0"}}`,
		`{"id":"bad-radius","name":"X","radius":"huge","colors":{"bg":"#000","surface":"#111","text":"#fff","accent":"#0f0"}}`,
	}
	for i, raw := range cases {
		if _, err := ParseThemeManifest([]byte(raw)); err == nil {
			t.Fatalf("case %d: expected parse error for %s", i, raw)
		}
	}
}

func TestManifestBackdropAndDeclarativeEffectsRoundTrip(t *testing.T) {
	raw := []byte(`{
		"id": "neon-glass",
		"name": "Neon Glass",
		"version": "1.2.0",
		"author": "Tester",
		"scheme": "dark",
		"backdrop": "acrylic",
		"colors": {
			"bg": "#0b1020",
			"surface": "#121a30",
			"border": "rgba(120, 210, 255, 0.25)",
			"text": "#f1f5f9",
			"text-muted": "#94a3b8",
			"accent": "#38bdf8"
		},
		"radius": "14px",
		"effects": {
			"ground": "warm-vignette",
			"scanlines": true,
			"layers": [
				{"type": "gradient", "anchor": "bottom-right", "w": "80%", "h": "45%", "from": "transparent", "to": "accent", "alpha": 0.12, "angle": 145},
				{"type": "grid", "color": "border", "alpha": 0.08, "step": 24, "thickness": 1},
				{"type": "rect", "anchor": "top-left", "x": "5%", "y": 4, "w": "90%", "h": 2, "color": "text", "alpha": 0.15, "radius": 1},
				{"type": "bracket", "anchor": "top-right", "x": 10, "y": 10, "arm": 14, "thickness": 1.5, "color": "rgba(255, 42, 122, 0.35)"},
				{"type": "petal", "anchor": "bottom-left", "x": "12%", "y": 36, "rx": 12, "ry": 6, "color": "#f472b6", "alpha": 0.14},
				{"type": "sparkle", "anchor": "top-left", "x": 28, "y": 40, "radius": 6, "color": "text-muted", "alpha": 0.18},
				{"type": "scanlines", "stage": "overlay", "scheme": "dark", "color": "#000000", "alpha": 0.04, "step": 6, "thickness": 1}
			]
		}
	}`)

	m, err := ParseThemeManifest(raw)
	if err != nil {
		t.Fatalf("ParseThemeManifest(neon-glass): %v", err)
	}
	p := PresetFromManifest(m, false)
	if !p.UsesVibrancy() || p.Backdrop == nil || p.Backdrop.Kind() != "acrylic" {
		t.Fatalf("expected acrylic backdrop on imported preset, got %+v", p.Backdrop)
	}
	if !p.Effects.HasGround() || !p.Effects.HasOverlay() || p.Effects.Ground != GroundWarmVignette || !p.Effects.Scanlines || len(p.Effects.Layers) != 7 {
		t.Fatalf("unexpected imported effects: %+v", p.Effects)
	}

	exported := ManifestFromPreset(p, p.Name(locales.In("en")), ResolveOptions{}, 0)
	encoded, err := MarshalThemeManifest(exported)
	if err != nil {
		t.Fatalf("MarshalThemeManifest: %v", err)
	}
	reparsed, err := ParseThemeManifest(encoded)
	if err != nil {
		t.Fatalf("ParseThemeManifest(re-exported): %v", err)
	}
	rebuilt := PresetFromManifest(reparsed, false)
	if rebuilt.Vibrancy() != p.Vibrancy() || !reflect.DeepEqual(rebuilt.Effects, p.Effects) {
		t.Fatalf("round-trip mismatch:\ngot:  backdrop=%v effects=%+v\nwant: backdrop=%v effects=%+v",
			rebuilt.Vibrancy(), rebuilt.Effects, p.Vibrancy(), p.Effects)
	}
}

func TestParseThemeManifestRejectsInvalidBackdropAndEffects(t *testing.T) {
	baseColors := `"colors":{"bg":"#0b1020","surface":"#121a30","text":"#f1f5f9","accent":"#38bdf8"}`
	manyLayers := strings.Repeat(`{"type":"rect","h":1,"color":"accent","alpha":0.05},`, MaxEffectLayers+1)
	manyLayers = strings.TrimSuffix(manyLayers, ",")

	cases := []struct {
		name string
		raw  string
	}{
		{"invalid backdrop", fmt.Sprintf(`{"id":"x","name":"X","backdrop":"blur",%s}`, baseColors)},
		{"unknown ground", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"ground":"matrix"}}`, baseColors)},
		{"unknown layer type", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"shadow","color":"accent","alpha":0.1}]}}`, baseColors)},
		{"invalid stage", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","stage":"middle","h":2,"color":"accent","alpha":0.1}]}}`, baseColors)},
		{"invalid scheme", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","scheme":"sepia","h":2,"color":"accent","alpha":0.1}]}}`, baseColors)},
		{"invalid anchor", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"bracket","anchor":"center","color":"accent","alpha":0.1}]}}`, baseColors)},
		{"too many layers", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[%s]}}`, baseColors, manyLayers)},
		{"alpha exceeds cap", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","h":2,"color":"accent","alpha":0.75}]}}`, baseColors)},
		{"alpha_dark exceeds cap", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","h":2,"color":"accent","alpha":0.1,"alpha_dark":0.85}]}}`, baseColors)},
		{"opaque hex without alpha", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","h":2,"color":"#ff2a7a"}]}}`, baseColors)},
		{"opaque rgba without alpha", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","h":2,"color":"rgba(255,42,122,0.9)"}]}}`, baseColors)},
		{"token color without alpha", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","h":2,"color":"accent"}]}}`, baseColors)},
		{"scanline step too small", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"scanlines","step":0.5,"color":"#000","alpha":0.05}]}}`, baseColors)},
		{"grid step too small", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"grid","step":1,"color":"accent","alpha":0.05}]}}`, baseColors)},
		{"petal missing size", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"petal","color":"accent","alpha":0.1}]}}`, baseColors)},
		{"sparkle missing radius", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"sparkle","color":"accent","alpha":0.1}]}}`, baseColors)},
		{"percentage over 100", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"gradient","h":"120%%","from":"accent","to":"transparent","alpha":0.1}]}}`, baseColors)},
		{"zero width", fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"rect","w":0,"h":2,"color":"accent","alpha":0.1}]}}`, baseColors)},
	}
	for _, tc := range cases {
		if _, err := ParseThemeManifest([]byte(tc.raw)); err == nil {
			t.Errorf("%s: expected ParseThemeManifest error, got nil for %s", tc.name, tc.raw)
		}
	}
}

func TestManifestCardStyleRoundTripAndValidation(t *testing.T) {
	raw := []byte(`{
		"id": "neon-card",
		"name": "Neon Card",
		"scheme": "dark",
		"colors": {
			"bg": "#080b16",
			"surface": "#11172a",
			"surface-hover": "#1a2340",
			"surface-pressed": "#222e52",
			"border": "#2a3b68",
			"text": "#f1f5f9",
			"text-muted": "#94a3b8",
			"accent": "#38bdf8"
		},
		"card": {
			"gradient": { "from": "surface", "to": "surface-hover", "angle": 145 },
			"border_widths": [1, 1, 1, 3],
			"border_style": "dashed",
			"border_gradient": { "from": "accent", "to": "#f43f8e", "alpha": 0.75, "angle": 90 },
			"shadow": { "x": 0, "y": 4, "blur": 14, "color": "accent", "alpha": 0.14, "hover_alpha": 0.30 },
			"inset_shadow": { "x": 0, "y": 1, "blur": 0, "color": "#ffffff", "alpha": 0.12 },
			"hover_lift": -3.5
		}
	}`)
	m, err := ParseThemeManifest(raw)
	if err != nil {
		t.Fatalf("ParseThemeManifest(neon-card): %v", err)
	}
	p := PresetFromManifest(m, false)
	if p.Card == nil || p.Card.Gradient == nil || p.Card.BorderGradient == nil || p.Card.Shadow == nil || p.Card.InsetShadow == nil {
		t.Fatalf("expected full CardStyle populated, got %+v", p.Card)
	}
	if p.Motion.CardHoverLift != -3.5 {
		t.Fatalf("expected CardHoverLift=-3.5, got %v", p.Motion.CardHoverLift)
	}

	exported := ManifestFromPreset(p, "Neon Card", ResolveOptions{}, 0)
	encoded, err := MarshalThemeManifest(exported)
	if err != nil {
		t.Fatalf("MarshalThemeManifest: %v", err)
	}
	reparsed, err := ParseThemeManifest(encoded)
	if err != nil {
		t.Fatalf("ParseThemeManifest(re-exported): %v", err)
	}
	rebuilt := PresetFromManifest(reparsed, false)
	if !reflect.DeepEqual(rebuilt.Card, p.Card) || rebuilt.Motion.CardHoverLift != p.Motion.CardHoverLift {
		t.Fatalf("card style round-trip mismatch:\ngot:  card=%+v lift=%v\nwant: card=%+v lift=%v",
			rebuilt.Card, rebuilt.Motion.CardHoverLift, p.Card, p.Motion.CardHoverLift)
	}

	baseColors := `"colors":{"bg":"#080b16","surface":"#11172a","text":"#f1f5f9","accent":"#38bdf8"}`
	invalid := []string{
		fmt.Sprintf(`{"id":"x","name":"X",%s,"card":{"border_style":"dotted"}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"card":{"border_width":10}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"card":{"hover_lift":-20}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"card":{"shadow":{"blur":80}}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"card":{"shadow":{"alpha":1.5}}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"card":{"gradient":{"from":"","to":"surface"}}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"card":{"border_gradient":{"from":"accent","to":"badcolor"}}}`, baseColors),
	}
	for i, bad := range invalid {
		if _, err := ParseThemeManifest([]byte(bad)); err == nil {
			t.Errorf("invalid case %d: expected error for %s", i, bad)
		}
	}
}

func TestManifestChromeControlsRadialAndRotateRoundTrip(t *testing.T) {
	raw := []byte(`{
		"id": "full-chrome",
		"name": "Full Chrome",
		"scheme": "dark",
		"backdrop": "acrylic",
		"backdrop_options": {
			"root_overlay_dark": 0.42,
			"surface_dark": 0.12,
			"border_dark": 0.16
		},
		"pill_controls": true,
		"colors": {
			"bg": "#080b16",
			"surface": "#11172a",
			"surface-hover": "#1a2340",
			"surface-pressed": "#222e52",
			"border": "#2a3b68",
			"text": "#f1f5f9",
			"text-muted": "#94a3b8",
			"accent": "#38bdf8"
		},
		"radius": "14px",
		"chrome": {
			"ghost_rest": true,
			"rest_bg_mix": 0.06,
			"rest_border_alpha": 0.75,
			"hover_bg_accent_mix": 0.18,
			"hover_border_mix": 0.65,
			"border_gradient": { "from": "accent", "to": "#f43f8e", "alpha": 0.60, "angle": 90 },
			"inset_shadow": { "x": 0, "y": 1, "blur": 0, "color": "#ffffff", "alpha": 0.14 },
			"active_glow": { "x": 0, "y": 0, "blur": 12, "color": "accent", "alpha": 0.40 }
		},
		"card_actions": {
			"pill": false,
			"radius": 6,
			"ghost_rest": true,
			"hover_bg_accent_mix": 0.20,
			"hover_border_mix": 0.70
		},
		"tags": {
			"pill": true,
			"saturation": 0.82,
			"accent_mix": 0.35,
			"border_width": 1.5,
			"shadow_blur": 10
		},
		"scrollbar": {
			"thumb_width": 6,
			"track_width": 10,
			"square": true,
			"flush": true,
			"accent_mix": 0.50,
			"track_alpha_dark": 0.08
		},
		"effects": {
			"layers": [
				{ "type": "radial", "anchor": "top-right", "x": "15%", "y": "12%", "radius": 260, "from": "accent", "to": "transparent", "alpha": 0.18 },
				{ "type": "petal", "anchor": "top-right", "x": 40, "y": 40, "rx": 14, "ry": 7, "rotate": -32, "color": "accent", "alpha": 0.12 },
				{ "type": "rect", "anchor": "bottom-left", "x": 20, "y": 20, "w": 24, "h": 2, "rotate": 45, "color": "#f43f8e", "alpha": 0.25 }
			]
		}
	}`)
	m, err := ParseThemeManifest(raw)
	if err != nil {
		t.Fatalf("ParseThemeManifest(full-chrome): %v", err)
	}
	p := PresetFromManifest(m, false)
	if !p.Metrics.PillControls || p.Metrics.HeaderBtnRadius != p.Metrics.HeaderBtnSize/2 {
		t.Fatalf("expected pill_controls=true and circular header buttons, got %+v", p.Metrics)
	}
	if p.Backdrop == nil || p.Backdrop.RootOverlayDark != 0.42 || p.Backdrop.SurfaceDark != 0.12 {
		t.Fatalf("expected backdrop_options applied, got %+v", p.Backdrop)
	}
	if p.Chrome == nil || p.Chrome.BorderGradient == nil || p.Chrome.ActiveGlow == nil {
		t.Fatalf("expected ChromeStyle populated, got %+v", p.Chrome)
	}
	if p.CardActions.Pill || p.CardActions.Radius != 6 || !p.CardActions.GhostRest {
		t.Fatalf("expected card_actions patch applied, got %+v", p.CardActions)
	}
	if !p.Tags.Pill || p.Tags.Saturation != 0.82 || p.Tags.AccentMix != 0.35 {
		t.Fatalf("expected tags patch applied, got %+v", p.Tags)
	}
	if !p.Scrollbar.Square || !p.Scrollbar.Flush || p.Scrollbar.ThumbWidth != 6 {
		t.Fatalf("expected scrollbar patch applied, got %+v", p.Scrollbar)
	}

	exported := ManifestFromPreset(p, "Full Chrome", ResolveOptions{}, 0)
	encoded, err := MarshalThemeManifest(exported)
	if err != nil {
		t.Fatalf("MarshalThemeManifest: %v", err)
	}
	reparsed, err := ParseThemeManifest(encoded)
	if err != nil {
		t.Fatalf("ParseThemeManifest(re-exported): %v", err)
	}
	rebuilt := PresetFromManifest(reparsed, false)
	if !reflect.DeepEqual(rebuilt.Chrome, p.Chrome) || !reflect.DeepEqual(rebuilt.Controls, p.Controls) || !reflect.DeepEqual(rebuilt.Effects, p.Effects) {
		t.Fatalf("round-trip mismatch:\ngot:  chrome=%+v controls=%+v effects=%+v\nwant: chrome=%+v controls=%+v effects=%+v",
			rebuilt.Chrome, rebuilt.Controls, rebuilt.Effects, p.Chrome, p.Controls, p.Effects)
	}

	baseColors := `"colors":{"bg":"#080b16","surface":"#11172a","text":"#f1f5f9","accent":"#38bdf8"}`
	invalid := []string{
		fmt.Sprintf(`{"id":"x","name":"X",%s,"backdrop_options":{"surface_dark":0.2}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X","backdrop":"mica",%s,"backdrop_options":{"surface_dark":2.0}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"chrome":{"rest_bg_mix":1.5}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"tags":{"saturation":1.2}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"scrollbar":{"thumb_width":40}}`, baseColors),
		fmt.Sprintf(`{"id":"x","name":"X",%s,"effects":{"layers":[{"type":"petal","rx":10,"ry":5,"rotate":400,"color":"accent","alpha":0.1}]}}`, baseColors),
	}
	for i, bad := range invalid {
		if _, err := ParseThemeManifest([]byte(bad)); err == nil {
			t.Errorf("invalid case %d: expected error for %s", i, bad)
		}
	}
}
