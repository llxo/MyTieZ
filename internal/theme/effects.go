package theme

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

type cachedScanlines struct {
	rect ui.Rect
	path ui.Path
}

var (
	scanlineCache  atomic.Pointer[cachedScanlines]
	cyberGridCache atomic.Pointer[cachedScanlines]
)

// PaintGround draws static, zero-polling theme background decorations under window content.
func PaintGround(p *ui.Painter, r ui.Rect, preset Preset, t *ui.Theme) {
	if r.W <= 0 || r.H <= 0 || !preset.Effects.HasGround() {
		return
	}

	switch preset.Effects.Ground {
	case GroundCyberpunk:
		paintCyberpunkGlow(p, r, t)
	case GroundSakura:
		paintSakuraPetals(p, r, t)
	case GroundWarmVignette:
		paintTopWash(p, r, t.Accent, 0.08, 0.45)
	case GroundGold:
		paintGoldGlow(p, r, t)
	case GroundMochiSparkles:
		paintMochiSparkles(p, r, t)
	}
}

// PaintOverlay draws static, zero-polling theme foreground overlay effects (such as scanlines).
func PaintOverlay(p *ui.Painter, r ui.Rect, preset Preset, t *ui.Theme) {
	if r.W <= 0 || r.H <= 0 || !preset.Effects.Scanlines {
		return
	}
	lineAlpha := float32(0.025)
	if t.Dark {
		lineAlpha = 0.05
	}
	lineCol := ui.RGBA(0, 0, 0, lineAlpha)
	cached := scanlineCache.Load()
	if cached == nil || cached.rect != r {
		entry := &cachedScanlines{rect: r}
		x0, x1 := r.X, r.X+r.W
		for y := r.Y; y < r.Y+r.H; y += 4 {
			entry.path.MoveTo(x0, y).LineTo(x1, y).LineTo(x1, y+1).LineTo(x0, y+1).Close()
		}
		scanlineCache.Store(entry)
		cached = entry
	}
	p.FillPath(&cached.path, lineCol)
}

func paintCyberpunkGlow(p *ui.Painter, r ui.Rect, t *ui.Theme) {
	topAlpha := float32(0.08)
	botAlpha := float32(0.08)
	gridAlpha := float32(0.038)
	hudAlpha := float32(0.24)
	magenta := ui.Hex("#ff2a7a")
	if t.Dark {
		topAlpha = 0.15
		botAlpha = 0.15
		gridAlpha = 0.055
		hudAlpha = 0.34
	}
	topRect := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H * 0.55}
	p.FillGradient(topRect, ui.LinearGradient{
		From:  t.Accent.Alpha(topAlpha),
		To:    ui.Transparent,
		Angle: 140,
		Oklab: true,
	}, 0)

	botH := r.H * 0.55
	botRect := ui.Rect{X: r.X, Y: r.Y + r.H - botH, W: r.W, H: botH}
	p.FillGradient(botRect, ui.LinearGradient{
		From:  ui.Transparent,
		To:    magenta.Alpha(botAlpha),
		Angle: 140,
		Oklab: true,
	}, 0)

	// Subtle static cyber HUD grid behind translucent cards.
	const step float32 = 28
	cached := cyberGridCache.Load()
	if cached == nil || cached.rect != r {
		entry := &cachedScanlines{rect: r}
		x0, x1 := r.X, r.X+r.W
		y0, y1 := r.Y, r.Y+r.H
		for x := x0 + step; x < x1; x += step {
			entry.path.MoveTo(x, y0).LineTo(x+1, y0).LineTo(x+1, y1).LineTo(x, y1).Close()
		}
		for y := y0 + step; y < y1; y += step {
			entry.path.MoveTo(x0, y).LineTo(x1, y).LineTo(x1, y+1).LineTo(x0, y+1).Close()
		}
		cyberGridCache.Store(entry)
		cached = entry
	}
	p.FillPath(&cached.path, t.Accent.Alpha(gridAlpha))

	// Crisp top neon edge & diagonal HUD corner reticles.
	p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1.5}, t.Accent.Alpha(hudAlpha), 0)
	const arm, thick float32 = 16, 1.5
	var hud ui.Path
	// Top-left cyan bracket
	hud.MoveTo(r.X+8, r.Y+8).LineTo(r.X+8+arm, r.Y+8).LineTo(r.X+8+arm, r.Y+8+thick).
		LineTo(r.X+8+thick, r.Y+8+thick).LineTo(r.X+8+thick, r.Y+8+arm).LineTo(r.X+8, r.Y+8+arm).Close()
	p.FillPath(&hud, t.Accent.Alpha(hudAlpha))
	// Bottom-right magenta bracket
	hud.Reset()
	bx, by := r.X+r.W-8, r.Y+r.H-8
	hud.MoveTo(bx, by).LineTo(bx-arm, by).LineTo(bx-arm, by-thick).
		LineTo(bx-thick, by-thick).LineTo(bx-thick, by-arm).LineTo(bx, by-arm).Close()
	p.FillPath(&hud, magenta.Alpha(hudAlpha))
}

func paintTopWash(p *ui.Painter, r ui.Rect, accent ui.Color, alpha, heightRatio float32) {
	washRect := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H * heightRatio}
	p.FillGradient(washRect, ui.LinearGradient{
		From:  accent.Alpha(alpha),
		To:    ui.Transparent,
		Angle: 180,
		Oklab: true,
	}, 0)
}

func paintGoldGlow(p *ui.Painter, r ui.Rect, t *ui.Theme) {
	topAlpha := float32(0.08)
	botAlpha := float32(0.06)
	edgeAlpha := float32(0.26)
	if t.Dark {
		topAlpha = 0.14
		botAlpha = 0.10
		edgeAlpha = 0.36
	}
	p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H * 0.52}, ui.LinearGradient{
		From:  t.Accent.Alpha(topAlpha),
		To:    ui.Transparent,
		Angle: 135,
		Oklab: true,
	}, 0)
	botH := r.H * 0.42
	p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - botH, W: r.W, H: botH}, ui.LinearGradient{
		From:  ui.Transparent,
		To:    t.Accent.Alpha(botAlpha),
		Angle: 135,
		Oklab: true,
	}, 0)
	// Subtle brushed-gold top & bottom metallic hairline accents.
	p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1.5}, t.Accent.Alpha(edgeAlpha), 0)
	p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1.5, W: r.W, H: 1.5}, t.Accent.Alpha(edgeAlpha*0.65), 0)
}

func paintSakuraPetals(p *ui.Painter, r ui.Rect, t *ui.Theme) {
	baseAlpha := float32(0.09)
	if t.Dark {
		baseAlpha = 0.12
	}
	col := t.Accent.Alpha(baseAlpha)
	softCol := t.Accent.Alpha(baseAlpha * 0.72)

	petals := []struct {
		x, y, rx, ry float32
		c            ui.Color
	}{
		{r.X + r.W - 44, r.Y + 46, 15, 8, col},
		{r.X + r.W - 86, r.Y + 26, 10, 5.5, softCol},
		{r.X + r.W - 28, r.Y + 96, 11, 6, softCol},
		{r.X + 42, r.Y + r.H - 46, 16, 8.5, col},
		{r.X + 86, r.Y + r.H - 28, 10, 5.5, softCol},
		{r.X + 26, r.Y + r.H - 94, 11, 6, softCol},
	}

	var path ui.Path
	for _, pt := range petals {
		path.Reset()
		path.MoveTo(pt.x-pt.rx, pt.y).
			QuadTo(pt.x, pt.y-pt.ry*1.4, pt.x+pt.rx, pt.y).
			QuadTo(pt.x, pt.y+pt.ry*1.4, pt.x-pt.rx, pt.y).
			Close()
		p.FillPath(&path, pt.c)
	}
}

func paintMochiSparkles(p *ui.Painter, r ui.Rect, t *ui.Theme) {
	accentCol := t.Accent.Alpha(0.16)
	mutedCol := t.TextMuted.Alpha(0.12)

	stars := []struct {
		x, y, rad float32
		c         ui.Color
	}{
		{r.X + r.W - 38, r.Y + 42, 7.5, accentCol},
		{r.X + r.W - 82, r.Y + 28, 4.5, mutedCol},
		{r.X + r.W - 24, r.Y + 92, 5.0, accentCol},
		{r.X + 34, r.Y + 112, 4.5, mutedCol},
		{r.X + 38, r.Y + r.H - 44, 7.5, accentCol},
		{r.X + 84, r.Y + r.H - 26, 4.5, mutedCol},
		{r.X + r.W - 46, r.Y + r.H - 68, 5.5, mutedCol},
	}

	var path ui.Path
	for _, st := range stars {
		inner := st.rad * 0.24
		path.Reset()
		path.MoveTo(st.x, st.y-st.rad).
			QuadTo(st.x+inner, st.y-inner, st.x+st.rad, st.y).
			QuadTo(st.x+inner, st.y+inner, st.x, st.y+st.rad).
			QuadTo(st.x-inner, st.y+inner, st.x-st.rad, st.y).
			QuadTo(st.x-inner, st.y-inner, st.x, st.y-st.rad).
			Close()
		p.FillPath(&path, st.c)
	}
}
