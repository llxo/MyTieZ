package theme

import (
	"os"
	"path/filepath"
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
