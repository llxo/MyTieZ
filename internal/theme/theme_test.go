package theme

import (
	"image"
	"runtime"
	"slices"
	"testing"

	"mytiez/internal/store"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestPresetsMetadataGeometryAndMotion(t *testing.T) {
	if len(All) != len(store.BuiltinThemeIDs) {
		t.Fatalf("expected %d theme presets matching store.BuiltinThemeIDs, got %d", len(store.BuiltinThemeIDs), len(All))
	}
	gotIDs := make([]string, len(All))
	for i, p := range All {
		gotIDs[i] = p.ID
	}
	if !slices.Equal(gotIDs, store.BuiltinThemeIDs) {
		t.Fatalf("theme.All IDs %v diverged from store.BuiltinThemeIDs %v", gotIDs, store.BuiltinThemeIDs)
	}

	seen := make(map[string]bool, len(All))
	for _, p := range All {
		if p.ID == "" {
			t.Fatalf("found preset with empty ID")
		}
		if seen[p.ID] {
			t.Fatalf("duplicate preset ID %q", p.ID)
		}
		seen[p.ID] = true

		if p.Light == nil || p.Dark == nil {
			t.Fatalf("preset %q missing Light or Dark theme", p.ID)
		}
		if p.Metrics.RadiusCard <= 0 || p.Metrics.RadiusControl <= 0 || p.Metrics.RadiusGroup <= 0 || p.Metrics.RadiusMicro <= 0 {
			t.Fatalf("preset %q has non-positive radius metrics: %+v", p.ID, p.Metrics)
		}
		if p.Metrics.HeaderBtnSize <= 0 || p.Metrics.SearchBoxHeight <= 0 || p.Metrics.FilterPillHeight <= 0 || p.Metrics.PillHeight <= 0 || p.Metrics.CardActionSize <= 0 {
			t.Fatalf("preset %q has non-positive control dimensions: %+v", p.ID, p.Metrics)
		}
		if p.Motion.Color.Duration <= 0 || p.Motion.Card.Duration <= 0 || p.Motion.ListMove == nil || p.Motion.SwitchMs <= 0 {
			t.Fatalf("preset %q has invalid motion config: %+v", p.ID, p.Motion)
		}
		if p.CardActions.Gap <= 0 || p.CardActions.IconSize <= 0 || p.CardActions.BorderWidth < 0 || p.CardActions.RadiusFor(p.Metrics.CardActionSize) <= 0 {
			t.Fatalf("preset %q has invalid card action style: %+v", p.ID, p.CardActions)
		}
		if p.Scrollbar.ThumbWidth <= 0 || p.Scrollbar.TrackWidth < p.Scrollbar.ThumbWidth || p.Scrollbar.MinLength <= 0 {
			t.Fatalf("preset %q has invalid scrollbar style: %+v", p.ID, p.Scrollbar)
		}
		if p.Switch.Width <= p.Switch.Height || p.Switch.Height <= 0 || p.Switch.KnobInset <= 0 || p.Switch.TrackRadiusFor() <= 0 {
			t.Fatalf("preset %q has invalid switch style: %+v", p.ID, p.Switch)
		}
		if d := p.Switch.Height - 2*p.Switch.KnobInset; d <= 0 || p.Switch.KnobRadiusFor(d) <= 0 {
			t.Fatalf("preset %q has invalid switch knob geometry: %+v", p.ID, p.Switch)
		}
		if p.ScrollTop.Size <= 0 || p.ScrollTop.IconSize <= 0 || p.ScrollTop.RadiusFor() <= 0 || p.ScrollTop.BorderWidth < 0 {
			t.Fatalf("preset %q has invalid scroll-top style: %+v", p.ID, p.ScrollTop)
		}
		if p.OrderBadge.Size <= 0 || p.OrderBadge.FontSize <= 0 || p.OrderBadge.RadiusFor() <= 0 || p.OrderBadge.BorderWidth < 0 {
			t.Fatalf("preset %q has invalid order-badge style: %+v", p.ID, p.OrderBadge)
		}
		if p.Tags.PadX <= 0 || p.Tags.PadY <= 0 || p.Tags.Gap <= 0 || p.Tags.FontSize <= 0 || p.Tags.WideFontSize <= 0 || p.Tags.RadiusFor() <= 0 || p.Tags.BorderWidth <= 0 || p.Tags.AppliedBorderWidth <= 0 {
			t.Fatalf("preset %q has invalid tag style: %+v", p.ID, p.Tags)
		}
		if p.Light.ScrollbarStyle != p.Scrollbar.ResolveFor(p.Light) || p.Dark.ScrollbarStyle != p.Scrollbar.ResolveFor(p.Dark) {
			t.Fatalf("preset %q light/dark ui.Theme ScrollbarStyle out of sync with preset.Scrollbar", p.ID)
		}
		switch p.ID {
		case "mica", "acrylic":
			if !p.UsesVibrancy() || p.Backdrop == nil {
				t.Fatalf("expected %q to use vibrancy", p.ID)
			}
		default:
			if p.UsesVibrancy() || p.Vibrancy() != mygo.VibrancyNone {
				t.Fatalf("expected solid theme %q to have VibrancyNone, got %v", p.ID, p.Vibrancy())
			}
		}
	}

	mica := ByID("mica")
	if mica.Vibrancy() != mygo.VibrancyMica || !mica.Backdrop.IsMica || mica.Backdrop.RootOverlayDark != 0 || mica.Backdrop.RootOverlayLight != 0 {
		t.Fatalf("unexpected mica preset: %+v", mica.Backdrop)
	}
	acrylic := ByID("acrylic")
	if acrylic.Vibrancy() != mygo.VibrancyAcrylic || acrylic.Backdrop.IsMica || acrylic.Backdrop.RootOverlayDark <= 0 || acrylic.Backdrop.RootOverlayLight <= 0 {
		t.Fatalf("unexpected acrylic preset: %+v", acrylic.Backdrop)
	}

	term := ByID("terminal")
	def := ByID("default")
	matcha := ByID("matcha")

	if !(term.Metrics.RadiusCard < def.Metrics.RadiusCard && def.Metrics.RadiusCard < matcha.Metrics.RadiusCard) {
		t.Fatalf("expected terminal (%v) < default (%v) < matcha (%v) card radius",
			term.Metrics.RadiusCard, def.Metrics.RadiusCard, matcha.Metrics.RadiusCard)
	}
	wantTermFont := defaultTerminalFontForOS(runtime.GOOS)
	if term.Font != wantTermFont {
		t.Fatalf("expected terminal font %q, got %q", wantTermFont, term.Font)
	}
	if !matcha.Metrics.PillControls {
		t.Fatalf("expected matcha PillControls=true")
	}
	if matcha.Metrics.SearchRadius() != matcha.Metrics.SearchBoxHeight/2 {
		t.Fatalf("expected pill search radius %v, got %v", matcha.Metrics.SearchBoxHeight/2, matcha.Metrics.SearchRadius())
	}
	if def.Metrics.SearchRadius() != def.Metrics.RadiusControl {
		t.Fatalf("expected default search radius %v, got %v", def.Metrics.RadiusControl, def.Metrics.SearchRadius())
	}
	if !term.Effects.HasOverlay() || term.Effects.HasGround() {
		t.Fatalf("expected terminal to have overlay scanlines only, got %+v", term.Effects)
	}
	if !ByID("cyberpunk").Effects.HasGround() || !ByID("gold").Effects.HasGround() || !ByID("sakura").Effects.HasGround() || !ByID("aurora").Effects.HasGround() || !ByID("matcha").Effects.HasGround() {
		t.Fatalf("expected cyberpunk, gold, sakura, aurora, and matcha to enable ground effects")
	}
	if ByID("mono").Effects.HasGround() || ByID("mono").Effects.HasOverlay() {
		t.Fatalf("expected mono theme to remain pure minimal without effects")
	}
	if !def.CardActions.Pill || term.CardActions.Pill || !(term.CardActions.RadiusFor(term.Metrics.CardActionSize) < def.CardActions.RadiusFor(def.Metrics.CardActionSize)) {
		t.Fatalf("expected default pill card actions and terminal smaller micro radius, got def=%+v term=%+v", def.CardActions, term.CardActions)
	}
	if !term.Scrollbar.Square || !term.Scrollbar.Flush || term.Dark.ScrollbarStyle.Track.A == 0 {
		t.Fatalf("expected terminal scrollbar square/flush with phosphor track, got %+v", term.Dark.ScrollbarStyle)
	}
	if !mica.CardActions.GhostRest || !ByID("acrylic").CardActions.GhostRest {
		t.Fatalf("expected vibrancy themes to use ghost rest card action buttons")
	}
}

func TestCardActionAndScrollbarTokenResolution(t *testing.T) {
	def := ByID("default")
	th := def.ThemeFor(false)
	restBg, restBorder, restFg := def.CardActions.Colors(th, false, false, false, false)
	if restBg != th.Surface || restBorder != th.Border || restFg.A == 0 {
		t.Fatalf("unexpected default rest card action colors: bg=%+v border=%+v fg=%+v", restBg, restBorder, restFg)
	}
	actBg, actBorder, actFg := def.CardActions.Colors(th, true, false, false, false)
	if actBg != th.Accent || actBorder != th.Accent || actFg != th.AccentText {
		t.Fatalf("unexpected active card action colors: bg=%+v border=%+v fg=%+v", actBg, actBorder, actFg)
	}
	_, _, dangerFg := def.CardActions.Colors(th, false, true, false, true)
	if dangerFg != th.Danger {
		t.Fatalf("expected hovered danger action foreground %+v, got %+v", th.Danger, dangerFg)
	}
	mica := ByID("mica")
	micaRestBg, _, _ := mica.CardActions.Colors(mica.ThemeFor(true), false, false, false, false)
	if micaRestBg != ui.Transparent {
		t.Fatalf("expected mica ghost rest action background transparent, got %+v", micaRestBg)
	}

	sakuraCustom := Resolve(ResolveOptions{
		ThemeID:     "sakura",
		ColorMode:   "dark",
		AccentColor: "#10b981",
		TextColor:   "#f8fafc",
	})
	wantBar := ByID("sakura").Scrollbar.ResolveFor(sakuraCustom)
	if sakuraCustom.ScrollbarStyle != wantBar || sakuraCustom.Scrollbar != wantBar.Thumb || sakuraCustom.ScrollbarWidth != wantBar.ThumbWidth {
		t.Fatalf("expected custom accent/text override to update ScrollbarStyle: got=%+v want=%+v", sakuraCustom.ScrollbarStyle, wantBar)
	}
	if sakuraCustom.ScrollbarStyle.Thumb == ByID("sakura").Dark.ScrollbarStyle.Thumb {
		t.Fatalf("expected overridden sakura scrollbar thumb color to differ from unoverridden preset")
	}
}

func TestResolveThemeFontAccentAndDefaultIdentity(t *testing.T) {
	if got := Resolve(ResolveOptions{ThemeID: "default", ColorMode: "light"}); got != LightDefault {
		t.Fatalf("expected default light theme to return LightDefault pointer directly")
	}
	if got := Resolve(ResolveOptions{ThemeID: "default", ColorMode: "dark"}); got != DarkDefault {
		t.Fatalf("expected default dark theme to return DarkDefault pointer directly")
	}
	// Solid themes stay opaque/unmodified even if host Vibrancy flag is true.
	if got := Resolve(ResolveOptions{ThemeID: "default", ColorMode: "light", Vibrancy: true}); got != LightDefault {
		t.Fatalf("expected solid default theme to ignore Vibrancy=true")
	}

	micaLight := Resolve(ResolveOptions{ThemeID: "mica", ColorMode: "light", Vibrancy: true})
	if micaLight.Surface.A >= 255 {
		t.Fatalf("expected translucent surface for mica under vibrancy, got alpha=%d", micaLight.Surface.A)
	}
	if bg := RootBackground("mica", micaLight, true); bg != ui.Transparent {
		t.Fatalf("expected transparent RootBackground for mica, got %+v", bg)
	}

	acrylicLight := Resolve(ResolveOptions{ThemeID: "acrylic", ColorMode: "light", Vibrancy: true})
	if bg := RootBackground("acrylic", acrylicLight, true); bg.A == 0 || bg.A >= 255 {
		t.Fatalf("expected semi-transparent RootBackground veil for acrylic, got %+v", bg)
	}

	termLight := Resolve(ResolveOptions{ThemeID: "terminal", ColorMode: "light"})
	wantTermFont := defaultTerminalFontForOS(runtime.GOOS)
	if termLight.Font != wantTermFont {
		t.Fatalf("expected terminal resolved font %q, got %q", wantTermFont, termLight.Font)
	}

	customFont := Resolve(ResolveOptions{ThemeID: "terminal", ColorMode: "light", FontFamily: "Segoe UI"})
	if customFont.Font != "Segoe UI" {
		t.Fatalf("expected user FontFamily to override terminal default font, got %q", customFont.Font)
	}

	customAccent := Resolve(ResolveOptions{ThemeID: "sakura", ColorMode: "dark", AccentColor: "#10b981"})
	if customAccent.Accent != ui.Hex("#10b981") {
		t.Fatalf("expected custom accent #10b981, got %+v", customAccent.Accent)
	}
	if customAccent.Background != ByID("sakura").Dark.Background {
		t.Fatalf("expected custom accent to preserve sakura dark background")
	}
}

func TestResolveThemeSurfaceBorderTextOverrides(t *testing.T) {
	solid := Resolve(ResolveOptions{
		ThemeID:      "default",
		ColorMode:    "light",
		SurfaceColor: "#f0f4f8",
		BorderColor:  "#cbd5e1",
		TextColor:    "#0f172a",
	})
	if solid.Surface != ui.Hex("#f0f4f8") {
		t.Fatalf("expected custom surface #f0f4f8, got %+v", solid.Surface)
	}
	if solid.SurfaceHover == solid.Surface || solid.SurfacePressed == solid.Surface {
		t.Fatalf("expected derived SurfaceHover/SurfacePressed to differ from Surface")
	}
	if solid.Border != ui.Hex("#cbd5e1") {
		t.Fatalf("expected custom border #cbd5e1, got %+v", solid.Border)
	}
	if solid.Text != ui.Hex("#0f172a") {
		t.Fatalf("expected custom text #0f172a, got %+v", solid.Text)
	}
	if solid.TextMuted == solid.Text || solid.TextMuted == solid.Surface {
		t.Fatalf("expected derived TextMuted between Text and Surface, got %+v", solid.TextMuted)
	}
	if solid.Background != LightDefault.Background {
		t.Fatalf("expected Background preserved from default light theme")
	}

	vib := Resolve(ResolveOptions{
		ThemeID:      "acrylic",
		ColorMode:    "dark",
		Vibrancy:     true,
		SurfaceColor: "#1e293b",
		BorderColor:  "#38bdf8",
		TextColor:    "#e2e8f0",
	})
	if vib.Surface.R != 0x1e || vib.Surface.G != 0x29 || vib.Surface.B != 0x3b || vib.Surface.A >= 255 {
		t.Fatalf("expected vibrancy surface RGB #1e293b with translucent alpha, got %+v", vib.Surface)
	}
	if vib.Border.R != 0x38 || vib.Border.G != 0xbd || vib.Border.B != 0xf8 || vib.Border.A >= 255 {
		t.Fatalf("expected vibrancy border RGB #38bdf8 with translucent alpha, got %+v", vib.Border)
	}
	if vib.Text != ui.Hex("#e2e8f0") || vib.TextMuted.A >= 255 {
		t.Fatalf("expected vibrancy text #e2e8f0 and translucent TextMuted, got text=%+v muted=%+v", vib.Text, vib.TextMuted)
	}

	invalid := Resolve(ResolveOptions{
		ThemeID:      "default",
		ColorMode:    "light",
		SurfaceColor: "not-a-color",
		BorderColor:  "#123",
		TextColor:    "xyz",
	})
	if invalid != LightDefault {
		t.Fatalf("expected invalid hex overrides to be ignored and return LightDefault")
	}

	bgOpacity := Resolve(ResolveOptions{
		ThemeID:         "default",
		ColorMode:       "light",
		BackgroundColor: "#e0f2fe",
		SurfaceOpacity:  0.60,
	})
	if bgOpacity.Background != ui.Hex("#e0f2fe") {
		t.Fatalf("expected custom Background #e0f2fe, got %+v", bgOpacity.Background)
	}
	if bgOpacity.Surface.A == 255 || bgOpacity.SurfaceHover.A == 255 || bgOpacity.SurfacePressed.A == 255 {
		t.Fatalf("expected translucent Surface/Hover/Pressed with SurfaceOpacity=0.60, got alphas=%d,%d,%d",
			bgOpacity.Surface.A, bgOpacity.SurfaceHover.A, bgOpacity.SurfacePressed.A)
	}

	// Ground-effect presets apply subtle default SurfaceOpacity while crisp presets remain opaque.
	for _, id := range []string{"sakura", "aurora", "cyberpunk", "gold", "matcha"} {
		resolved := Resolve(ResolveOptions{ThemeID: id, ColorMode: "dark"})
		if resolved.Surface.A >= 255 {
			t.Fatalf("expected ground-effect preset %q to resolve with translucent Surface, got alpha=%d", id, resolved.Surface.A)
		}
	}
	for _, id := range []string{"default", "mono", "terminal"} {
		resolved := Resolve(ResolveOptions{ThemeID: id, ColorMode: "dark"})
		if resolved.Surface.A != 255 {
			t.Fatalf("expected solid preset %q to remain opaque, got alpha=%d", id, resolved.Surface.A)
		}
	}
}

func TestEffectsPaintGroundAndOverlayRenderCleanly(t *testing.T) {
	customManifest, err := ParseThemeManifest([]byte(`{
		"id": "custom-fx",
		"name": "Custom FX",
		"scheme": "dark",
		"backdrop": "mica",
		"colors": {
			"bg": "#0b1020",
			"surface": "#121a30",
			"border": "rgba(120, 210, 255, 0.25)",
			"text": "#f1f5f9",
			"text-muted": "#94a3b8",
			"accent": "#38bdf8"
		},
		"effects": {
			"ground": "warm-vignette",
			"scanlines": true,
			"layers": [
				{"type": "gradient", "anchor": "bottom-right", "w": "75%", "h": "40%", "from": "transparent", "to": "accent", "alpha": 0.10, "angle": 145},
				{"type": "grid", "color": "border", "alpha": 0.06, "step": 24, "thickness": 1},
				{"type": "rect", "anchor": "top-left", "x": "4%", "y": 4, "w": "92%", "h": 2, "color": "text", "alpha": 0.14, "radius": 1},
				{"type": "bracket", "anchor": "top-left", "x": 8, "y": 8, "arm": 12, "thickness": 1.5, "color": "accent", "alpha": 0.25},
				{"type": "bracket", "anchor": "top-right", "x": 8, "y": 8, "arm": 12, "thickness": 1.5, "color": "accent", "alpha": 0.25},
				{"type": "bracket", "anchor": "bottom-left", "x": 8, "y": 8, "arm": 12, "thickness": 1.5, "color": "border", "alpha": 0.25},
				{"type": "bracket", "anchor": "bottom-right", "x": 8, "y": 8, "arm": 12, "thickness": 1.5, "color": "#ff2a7a", "alpha": 0.25},
				{"type": "radial", "anchor": "top-right", "x": "18%", "y": "14%", "radius": 240, "from": "accent", "to": "transparent", "alpha": 0.14},
				{"type": "petal", "anchor": "top-right", "x": "10%", "y": 40, "rx": 14, "ry": 7, "rotate": -28, "color": "accent", "alpha": 0.12},
				{"type": "rect", "anchor": "bottom-left", "x": 20, "y": 48, "w": 20, "h": 2, "rotate": 35, "color": "#ff2a7a", "alpha": 0.18},
				{"type": "sparkle", "anchor": "bottom-left", "x": 30, "y": 40, "radius": 6, "color": "text-muted", "alpha": 0.15},
				{"type": "scanlines", "stage": "overlay", "scheme": "dark", "color": "#000000", "alpha": 0.03, "step": 5, "thickness": 1}
			]
		}
	}`))
	if err != nil {
		t.Fatalf("ParseThemeManifest(custom-fx): %v", err)
	}
	presets := append(slices.Clone(All), PresetFromManifest(customManifest, false))

	for _, p := range presets {
		preset := p
		for _, tc := range []struct {
			name string
			dark bool
		}{
			{"light", false},
			{"dark", true},
		} {
			vibrancy := preset.UsesVibrancy()
			for _, size := range [][2]int{{400, 660}, {480, 720}} {
				tt := ui.NewTester(func(c *ui.Context) {
					th := ResolvePreset(preset, ResolveOptions{
						ThemeID:   preset.ID,
						ColorMode: map[bool]string{false: "light", true: "dark"}[tc.dark],
						Vibrancy:  vibrancy,
					})
					c.SetTheme(th)
					root := c.Root()
					if preset.Builtin {
						root.Background(RootBackground(preset.ID, th, vibrancy))
					} else {
						root.Background(th.Background)
					}
					if preset.Effects.HasGround() {
						root.Draw(func(painter *ui.Painter, r ui.Rect) {
							PaintGround(painter, r, preset, th)
						})
					}
					if preset.Effects.HasOverlay() {
						ui.Box(c.Key("overlay")).Absolute().Top(0).Right(0).Bottom(0).Left(0).PassThrough().
							Draw(func(painter *ui.Painter, r ui.Rect) {
								PaintOverlay(painter, r, preset, th)
							})
					}
				}, size[0], size[1])
				tt.Frame()
				tt.Frame()
				img := tt.Image()
				if img == nil || img.Bounds().Dx() != size[0] || img.Bounds().Dy() != size[1] {
					t.Fatalf("%s/%s size %v: unexpected headless image bounds %v", preset.ID, tc.name, size, img)
				}
				if (preset.Effects.HasGround() || preset.Effects.HasOverlay()) && !imageHasVariation(img) {
					t.Fatalf("%s/%s size %v: expected non-uniform pixels when ground/overlay effects are enabled", preset.ID, tc.name, size)
				}
			}
		}
	}
}

func imageHasVariation(img *image.RGBA) bool {
	b := img.Bounds()
	if b.Empty() {
		return false
	}
	first := img.RGBAAt(b.Min.X, b.Min.Y)
	for y := b.Min.Y; y < b.Max.Y; y += 3 {
		for x := b.Min.X; x < b.Max.X; x += 3 {
			if img.RGBAAt(x, y) != first {
				return true
			}
		}
	}
	return false
}

func TestEffectsPathCacheZeroAllocsInSteadyState(t *testing.T) {
	th := ByID("cyberpunk").Dark
	keys := []pathCacheKey{
		{kind: pathKindGrid, x: 0, y: 0, w: 400, h: 660, step: 28, thickness: 1},
		{kind: pathKindScanlines, x: 0, y: 0, w: 400, h: 660, step: 4, thickness: 1},
		{kind: pathKindRect, x: 20, y: 48, w: 20, h: 2, rotate: 35},
		{kind: pathKindBracket, anchor: 3, x: 392, y: 652, arm: 16, thickness: 1.5},
		{kind: pathKindPetal, x: 356, y: 46, rx: 15, ry: 8, rotate: -28},
		{kind: pathKindSparkle, x: 362, y: 42, radius: 7.5, rotate: 15},
	}
	for _, k := range keys {
		if got := getOrBuildEffectPath(k); got == nil {
			t.Fatalf("expected non-nil path for key %+v", k)
		}
	}
	if _, ok := lookupEffectBaseColor("rgba(255, 42, 122, 0.25)", th); !ok {
		t.Fatalf("expected rgba effect color to parse")
	}

	allocs := testing.AllocsPerRun(50, func() {
		for _, k := range keys {
			_ = getOrBuildEffectPath(k)
		}
		_, _ = lookupEffectBaseColor("accent", th)
		_, _ = lookupEffectBaseColor("text-muted", th)
		_, _ = lookupEffectBaseColor("border", th)
		_, _ = lookupEffectBaseColor("#ff2a7a", th)
		_, _ = lookupEffectBaseColor("rgba(255, 42, 122, 0.25)", th)
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocations in steady-state effect path/color lookup, got %v", allocs)
	}

	if got := selectLayerAlpha(0.95, 0, false); got != MaxEffectAlpha {
		t.Fatalf("expected runtime alpha clamp to %v, got %v", MaxEffectAlpha, got)
	}
}

func TestControlTokenStyles(t *testing.T) {
	def := ByID("default")
	term := ByID("terminal")
	mono := ByID("mono")

	if def.Switch.TrackRadiusFor() != def.Switch.Height/2 {
		t.Fatalf("expected default switch pill radius %v, got %v", def.Switch.Height/2, def.Switch.TrackRadiusFor())
	}
	if term.Switch.Pill || term.Switch.TrackRadiusFor() != term.Switch.Radius {
		t.Fatalf("expected terminal switch non-pill radius %v, got pill=%v r=%v", term.Switch.Radius, term.Switch.Pill, term.Switch.TrackRadiusFor())
	}
	if mono.Switch.KnobColor(mono.Dark, 1) != mono.Dark.AccentText {
		t.Fatalf("expected mono dark ON knob to use AccentText for contrast, got %+v vs %+v",
			mono.Switch.KnobColor(mono.Dark, 1), mono.Dark.AccentText)
	}

	restBg, _, restFg := def.ScrollTop.Colors(def.Light, def.Light.Surface, false, false)
	if restBg != def.Light.Surface || restFg != def.Light.Text {
		t.Fatalf("expected default scroll-top rest colors to match surface/text, got bg=%+v fg=%+v", restBg, restFg)
	}
	hovBg, hovBorder, hovFg := term.ScrollTop.Colors(term.Dark, term.Dark.Surface, true, false)
	if hovBg != term.Dark.Accent || hovBorder != term.Dark.Accent || hovFg != term.Dark.AccentText {
		t.Fatalf("expected hovered scroll-top to use accent colors, got bg=%+v border=%+v fg=%+v", hovBg, hovBorder, hovFg)
	}

	unBg, unBorder, _ := def.OrderBadge.Colors(def.Light, 0, false)
	if unBg != def.Light.SurfaceHover || unBorder != def.Light.Border {
		t.Fatalf("expected unchecked order badge to use SurfaceHover/Border, got bg=%+v border=%+v", unBg, unBorder)
	}
	hiBg, hiBorder, hiFg := mono.OrderBadge.Colors(mono.Dark, 1, true)
	if hiBg != mono.Dark.Accent || hiBorder != mono.Dark.Accent || hiFg != mono.Dark.AccentText {
		t.Fatalf("expected highlighted order badge to use Accent/AccentText, got bg=%+v border=%+v fg=%+v", hiBg, hiBorder, hiFg)
	}
	qBg, _, qFg := def.OrderBadge.Colors(def.Light, 2, false)
	if qFg != def.Light.Accent || qBg.A == 0 {
		t.Fatalf("expected queued non-highlighted badge to use Accent fg and tinted bg, got bg=%+v fg=%+v", qBg, qFg)
	}

	if !def.Tags.Pill || def.Tags.RadiusFor() != RadiusPill {
		t.Fatalf("expected default tags to use pill radius, got %+v", def.Tags)
	}
	if term.Tags.Pill || term.Tags.RadiusFor() != term.Tags.Radius || term.Tags.ShadowBlur != 0 {
		t.Fatalf("expected terminal tags to use sharp zero-shadow radius, got %+v", term.Tags)
	}
	if mono.Tags.Saturation != 0 || mono.Tags.ShadowBlur != 0 {
		t.Fatalf("expected mono tags to be achromatic and flat, got %+v", mono.Tags)
	}
	monoBorderA := mono.Tags.AccentColor(mono.Light, "work")
	monoBorderB := mono.Tags.AccentColor(mono.Light, "urgent")
	if monoBorderA.R != monoBorderA.G || monoBorderA.G != monoBorderA.B || monoBorderB.R != monoBorderB.G {
		t.Fatalf("expected mono tag borders to stay grayscale, got %+v and %+v", monoBorderA, monoBorderB)
	}
	for _, p := range All {
		for _, mode := range []string{"light", "dark"} {
			vib := p.UsesVibrancy()
			th := Resolve(ResolveOptions{ThemeID: p.ID, ColorMode: mode, Vibrancy: vib})
			bg := Over(th.Background, colorBlack)
			for _, hovered := range []bool{false, true} {
				chipBg, chipFg, _, _, _, _ := p.Tags.Colors(th, "work", hovered)
				if got := Contrast(Over(chipFg, Over(chipBg, bg)), Over(chipBg, bg)); got < 4.5 {
					t.Fatalf("%s/%s hovered=%v tag chip contrast = %.2f:1 (want >= 4.5:1)", p.ID, mode, hovered, got)
				}
				appBg, appFg, _, _, _, _ := p.Tags.AppliedColors(th, "work", hovered)
				if got := Contrast(Over(appFg, Over(appBg, bg)), Over(appBg, bg)); got < 4.5 {
					t.Fatalf("%s/%s hovered=%v applied tag chip contrast = %.2f:1 (want >= 4.5:1)", p.ID, mode, hovered, got)
				}
			}
		}
	}
}

func TestCompiledStyleEffectsCardsAndChrome(t *testing.T) {
	if needsOklabGradient(ui.RGB(0, 229, 255), ui.Transparent) {
		t.Fatalf("expected transparent-endpoint gradient to skip Oklab")
	}
	if needsOklabGradient(ui.RGB(16, 28, 46), ui.RGB(22, 38, 61)) {
		t.Fatalf("expected close-shade card gradient to skip Oklab")
	}
	if !needsOklabGradient(ui.RGB(0, 229, 255), ui.RGB(255, 42, 122)) {
		t.Fatalf("expected wide cross-hue gradient to keep Oklab")
	}

	for _, preset := range All {
		p := preset
		for _, dark := range []bool{false, true} {
			th := p.ThemeFor(dark)
			cs := CompileStyle(&p, th)
			if p.ID == "terminal" && !cs.HasOverlay() {
				t.Fatalf("expected terminal compiled style to have overlay scanlines")
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(th)
				c.Root().Background(th.Background)
				if cs.HasGround() {
					c.Root().Draw(func(pt *ui.Painter, r ui.Rect) {
						cs.PaintGround(pt, r)
					})
				}
				ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
					bg, border := cs.ChromeRestColors()
					btn := ui.ButtonBase(c).Size(32, 32).Radius(8).Background(bg)
					cs.ApplyChromeDecorations(btn, cs.ChromeBorderWidth(), border, true, false, false)

					card := ui.Box(c).FillWidth().Height(64).Radius(p.Metrics.RadiusCard)
					cs.ApplyCard(card, th, th.Surface, th.Border, false, false, false, false)
					if fade := cs.CardFadeColor(th, th.Surface, false, false, false); fade.A != 255 {
						t.Fatalf("%s dark=%v: expected opaque CardFadeColor, got alpha=%d", p.ID, dark, fade.A)
					}
					if fadeSel := cs.CardFadeColor(th, th.Surface.Mix(th.Accent, 0.08), false, false, true); fadeSel.A != 255 {
						t.Fatalf("%s dark=%v: expected opaque selected CardFadeColor, got alpha=%d", p.ID, dark, fadeSel.A)
					}
				})
				if cs.HasOverlay() {
					ui.Box(c.Key("compiled-overlay")).Absolute().Top(0).Right(0).Bottom(0).Left(0).PassThrough().Draw(func(pt *ui.Painter, r ui.Rect) {
						cs.PaintOverlay(pt, r)
					})
				}
			}, 320, 240)
			tt.Frame()
			img := tt.Image()
			if img == nil || !imageHasVariation(img) {
				t.Fatalf("%s dark=%v: expected rendered compiled theme output", p.ID, dark)
			}
		}
	}
}

func TestCardFadeColorMultiStopGradient(t *testing.T) {
	cs := &CompiledStyle{
		cardHasGradient: true,
		cardGradRest: ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: ui.RGB(0, 0, 0), At: 0},
				{Color: ui.RGB(0, 200, 0), At: 0.5},
				{Color: ui.RGB(0, 0, 200), At: 1},
			},
		},
	}
	got := cs.CardFadeColor(&ui.Theme{Background: ui.RGB(255, 255, 255)}, ui.RGB(10, 10, 10), false, false, false)
	want := ui.RGB(0, 200, 0).Mix(ui.RGB(0, 0, 200), 0.5)
	if got != want {
		t.Fatalf("CardFadeColor multi-stop = %+v, want %+v", got, want)
	}
}
