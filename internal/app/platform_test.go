package app

import (
	"slices"
	"testing"

	"mytiez/internal/store"
	"mytiez/locales"

	"github.com/egoist/mygo/ui"
)

func withCurrentOS(t *testing.T, goos string) {
	t.Helper()
	prev := currentOS
	currentOS = goos
	t.Cleanup(func() {
		currentOS = prev
	})
}

func TestPlatformDefaultsAndHelpersForDarwin(t *testing.T) {
	withCurrentOS(t, "darwin")

	if !isDarwin() {
		t.Fatal("expected isDarwin() to be true")
	}
	if !supportsNoFocusMode() {
		t.Fatal("expected NoFocusMode to be supported on darwin")
	}
	if supportsEdgeDocking() || supportsRestartAdmin() || supportsWinVOverride() || supportsPasteMethodChoice() {
		t.Fatal("expected Windows-only feature capabilities to be false on darwin")
	}

	shortcuts := defaultGlobalShortcutsForOS("darwin")
	if len(shortcuts) == 0 || shortcuts[0] != "Cmd+Shift+V" {
		t.Fatalf("unexpected darwin default shortcuts: %v", shortcuts)
	}

	if got := modifierPartsForOS("darwin", ui.Super|ui.Shift); !slices.Equal(got, []string{"Shift", "Cmd"}) {
		t.Fatalf("darwin modifierParts = %v, want [Shift Cmd]", got)
	}
	if got := modifierPartsForOS("windows", ui.Super|ui.Shift); !slices.Equal(got, []string{"Shift", "Win"}) {
		t.Fatalf("windows modifierParts = %v, want [Shift Win]", got)
	}

	cmd, args := buildLaunchCommand("darwin", "/Applications/TextEdit.app", "/tmp/note.txt", true)
	if cmd != "open" || !slices.Equal(args, []string{"-a", "/Applications/TextEdit.app", "/tmp/note.txt"}) {
		t.Fatalf("darwin launch command = (%q, %v)", cmd, args)
	}

	msgs := locales.Messages{}
	if got := fmtDefaultFontLabel(msgs); got != msgs.SettingsFontDefault() {
		t.Fatalf("darwin default font label = %q, want %q", got, msgs.SettingsFontDefault())
	}

	app := &clipApp{}
	if !app.shouldPanelAlwaysOnTop(true) {
		t.Fatal("expected darwin panel to stay always-on-top even when focused and unpinned")
	}
	withCurrentOS(t, "windows")
	if app.shouldPanelAlwaysOnTop(true) {
		t.Fatal("expected windows focused unpinned panel not to force always-on-top")
	}
	if !app.shouldPanelAlwaysOnTop(false) {
		t.Fatal("expected windows unfocused panel to stay always-on-top")
	}
}

func TestDarwinUnsupportedFeaturesIntercepted(t *testing.T) {
	withCurrentOS(t, "darwin")
	prevElev := elevatedAutoStartSupportedFn
	elevatedAutoStartSupportedFn = func() bool { return false }
	t.Cleanup(func() { elevatedAutoStartSupportedFn = prevElev })

	wantToast := locales.StatusFeatureUnsupported()
	a := &clipApp{
		settings: store.Settings{
			PasteMethod: "ctrl_v",
		},
	}

	// 1. Restart as admin
	a.pendingToast = ""
	a.restartAsAdmin(locales.Messages{})
	if a.restartingAdmin || a.pendingToast != wantToast {
		t.Fatalf("restartAsAdmin: restartingAdmin=%v toast=%q want %q", a.restartingAdmin, a.pendingToast, wantToast)
	}

	// 2. Elevated autostart
	a.pendingToast = ""
	a.setAutoStartMode("admin")
	if a.settings.ElevatedAutoStart || a.pendingToast != wantToast {
		t.Fatalf("setAutoStartMode(admin): elevated=%v toast=%q want %q", a.settings.ElevatedAutoStart, a.pendingToast, wantToast)
	}

	// 3. No-focus mode (now supported on darwin)
	a.pendingToast = ""
	a.applyNoFocusMode(true)
	if !a.settings.NoFocusMode || a.pendingToast != "" {
		t.Fatalf("applyNoFocusMode(true): noFocus=%v toast=%q", a.settings.NoFocusMode, a.pendingToast)
	}

	// 4. Win+V override
	a.pendingToast = ""
	a.settings.OverrideWinV = true
	a.applyWinVOverride()
	if a.settings.OverrideWinV || a.pendingToast != wantToast {
		t.Fatalf("applyWinVOverride: override=%v toast=%q want %q", a.settings.OverrideWinV, a.pendingToast, wantToast)
	}

	// 5. Paste method choice (non-ctrl_v intercepted, ctrl_v allowed)
	for _, method := range []string{"auto", "shift_insert", "game_mode"} {
		a.pendingToast = ""
		a.setPasteMethod(method)
		if a.settings.PasteMethod != "ctrl_v" || a.pendingToast != wantToast {
			t.Fatalf("setPasteMethod(%q): method=%q toast=%q want %q", method, a.settings.PasteMethod, a.pendingToast, wantToast)
		}
	}
	a.pendingToast = ""
	a.setPasteMethod("ctrl_v")
	if a.settings.PasteMethod != "ctrl_v" || a.pendingToast != "" {
		t.Fatalf("setPasteMethod(ctrl_v): method=%q toast=%q", a.settings.PasteMethod, a.pendingToast)
	}
}
