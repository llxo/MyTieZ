package theme

import (
	"math"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

const maxCachedEffectEntries = 128

type pathCacheKind uint8

const (
	pathKindGrid pathCacheKind = iota + 1
	pathKindScanlines
	pathKindRect
	pathKindBracket
	pathKindPetal
	pathKindSparkle
)

type pathCacheKey struct {
	kind      pathCacheKind
	anchor    uint8
	x, y      float32
	w, h      float32
	step      float32
	thickness float32
	arm       float32
	rx, ry    float32
	radius    float32
	rotate    float32
}

var effectPathCache = struct {
	mu      sync.RWMutex
	entries map[pathCacheKey]*ui.Path
}{
	entries: make(map[pathCacheKey]*ui.Path, 32),
}

var effectColorCache = struct {
	mu      sync.RWMutex
	entries map[string]ui.Color
}{
	entries: make(map[string]ui.Color, 16),
}

func ptrFloat32(v float32) *float32 { return &v }

var (
	builtinScanlinesLayer = EffectLayer{
		Type:      EffectScanlines,
		Stage:     EffectStageOverlay,
		Color:     "#000000",
		Alpha:     0.025,
		AlphaDark: 0.05,
		Step:      4,
		Thickness: 1,
	}

	builtinWarmVignetteLayers = []EffectLayer{
		{
			Type:  EffectGradient,
			From:  "accent",
			To:    "transparent",
			Alpha: 0.08,
			H:     RelDim(0.45),
			Angle: ptrFloat32(180),
		},
	}

	builtinCyberpunkLayers = []EffectLayer{
		{
			Type:      EffectGradient,
			From:      "accent",
			To:        "transparent",
			Alpha:     0.08,
			AlphaDark: 0.15,
			H:         RelDim(0.55),
			Angle:     ptrFloat32(140),
		},
		{
			Type:      EffectGradient,
			Anchor:    EffectAnchorBottomLeft,
			From:      "transparent",
			To:        "#ff2a7a",
			Alpha:     0.08,
			AlphaDark: 0.15,
			H:         RelDim(0.55),
			Angle:     ptrFloat32(140),
		},
		{
			Type:      EffectGrid,
			Color:     "accent",
			Alpha:     0.038,
			AlphaDark: 0.055,
			Step:      28,
			Thickness: 1,
		},
		{
			Type:      EffectRect,
			Color:     "accent",
			Alpha:     0.24,
			AlphaDark: 0.34,
			H:         PxDim(1.5),
		},
		{
			Type:      EffectBracket,
			Anchor:    EffectAnchorTopLeft,
			X:         PxDim(8),
			Y:         PxDim(8),
			Arm:       16,
			Thickness: 1.5,
			Color:     "accent",
			Alpha:     0.24,
			AlphaDark: 0.34,
		},
		{
			Type:      EffectBracket,
			Anchor:    EffectAnchorBottomRight,
			X:         PxDim(8),
			Y:         PxDim(8),
			Arm:       16,
			Thickness: 1.5,
			Color:     "#ff2a7a",
			Alpha:     0.24,
			AlphaDark: 0.34,
		},
	}

	builtinGoldLayers = []EffectLayer{
		{
			Type:      EffectGradient,
			From:      "accent",
			To:        "transparent",
			Alpha:     0.08,
			AlphaDark: 0.14,
			H:         RelDim(0.52),
			Angle:     ptrFloat32(135),
		},
		{
			Type:      EffectGradient,
			Anchor:    EffectAnchorBottomLeft,
			From:      "transparent",
			To:        "accent",
			Alpha:     0.06,
			AlphaDark: 0.10,
			H:         RelDim(0.42),
			Angle:     ptrFloat32(135),
		},
		{
			Type:      EffectRect,
			Color:     "accent",
			Alpha:     0.26,
			AlphaDark: 0.36,
			H:         PxDim(1.5),
		},
		{
			Type:      EffectRect,
			Anchor:    EffectAnchorBottomLeft,
			Color:     "accent",
			Alpha:     0.169,
			AlphaDark: 0.234,
			H:         PxDim(1.5),
		},
	}

	builtinSakuraLayers = []EffectLayer{
		{Type: EffectPetal, Anchor: EffectAnchorTopRight, X: PxDim(44), Y: PxDim(46), RX: 15, RY: 8, Color: "accent", Alpha: 0.09, AlphaDark: 0.12},
		{Type: EffectPetal, Anchor: EffectAnchorTopRight, X: PxDim(86), Y: PxDim(26), RX: 10, RY: 5.5, Color: "accent", Alpha: 0.0648, AlphaDark: 0.0864},
		{Type: EffectPetal, Anchor: EffectAnchorTopRight, X: PxDim(28), Y: PxDim(96), RX: 11, RY: 6, Color: "accent", Alpha: 0.0648, AlphaDark: 0.0864},
		{Type: EffectPetal, Anchor: EffectAnchorBottomLeft, X: PxDim(42), Y: PxDim(46), RX: 16, RY: 8.5, Color: "accent", Alpha: 0.09, AlphaDark: 0.12},
		{Type: EffectPetal, Anchor: EffectAnchorBottomLeft, X: PxDim(86), Y: PxDim(28), RX: 10, RY: 5.5, Color: "accent", Alpha: 0.0648, AlphaDark: 0.0864},
		{Type: EffectPetal, Anchor: EffectAnchorBottomLeft, X: PxDim(26), Y: PxDim(94), RX: 11, RY: 6, Color: "accent", Alpha: 0.0648, AlphaDark: 0.0864},
	}

	builtinMochiLayers = []EffectLayer{
		{Type: EffectSparkle, Anchor: EffectAnchorTopRight, X: PxDim(38), Y: PxDim(42), Radius: 7.5, Color: "accent", Alpha: 0.16},
		{Type: EffectSparkle, Anchor: EffectAnchorTopRight, X: PxDim(82), Y: PxDim(28), Radius: 4.5, Color: "text-muted", Alpha: 0.12},
		{Type: EffectSparkle, Anchor: EffectAnchorTopRight, X: PxDim(24), Y: PxDim(92), Radius: 5.0, Color: "accent", Alpha: 0.16},
		{Type: EffectSparkle, Anchor: EffectAnchorTopLeft, X: PxDim(34), Y: PxDim(112), Radius: 4.5, Color: "text-muted", Alpha: 0.12},
		{Type: EffectSparkle, Anchor: EffectAnchorBottomLeft, X: PxDim(38), Y: PxDim(44), Radius: 7.5, Color: "accent", Alpha: 0.16},
		{Type: EffectSparkle, Anchor: EffectAnchorBottomLeft, X: PxDim(84), Y: PxDim(26), Radius: 4.5, Color: "text-muted", Alpha: 0.12},
		{Type: EffectSparkle, Anchor: EffectAnchorBottomRight, X: PxDim(46), Y: PxDim(68), Radius: 5.5, Color: "text-muted", Alpha: 0.12},
	}
)

func builtinGroundLayers(g GroundEffect) []EffectLayer {
	switch g {
	case GroundCyberpunk:
		return builtinCyberpunkLayers
	case GroundSakura:
		return builtinSakuraLayers
	case GroundWarmVignette:
		return builtinWarmVignetteLayers
	case GroundGold:
		return builtinGoldLayers
	case GroundMochiSparkles:
		return builtinMochiLayers
	default:
		return nil
	}
}

// PaintGround draws static, zero-polling theme background decorations under window content.
func PaintGround(p *ui.Painter, r ui.Rect, preset Preset, t *ui.Theme) {
	if p == nil || t == nil || r.W <= 0 || r.H <= 0 || !preset.Effects.HasGround() {
		return
	}
	budget := MaxEffectLayers
	for _, layer := range builtinGroundLayers(preset.Effects.Ground) {
		if budget <= 0 {
			return
		}
		paintEffectLayer(p, r, layer, t)
		budget--
	}
	for _, layer := range preset.Effects.Layers {
		if budget <= 0 {
			return
		}
		if layer.effectiveStage() == EffectStageGround {
			paintEffectLayer(p, r, layer, t)
			budget--
		}
	}
}

// PaintOverlay draws static, zero-polling theme foreground overlay effects (such as scanlines).
func PaintOverlay(p *ui.Painter, r ui.Rect, preset Preset, t *ui.Theme) {
	if p == nil || t == nil || r.W <= 0 || r.H <= 0 || !preset.Effects.HasOverlay() {
		return
	}
	budget := MaxEffectLayers
	if preset.Effects.Scanlines {
		paintEffectLayer(p, r, builtinScanlinesLayer, t)
		budget--
	}
	for _, layer := range preset.Effects.Layers {
		if budget <= 0 {
			return
		}
		if layer.effectiveStage() == EffectStageOverlay {
			paintEffectLayer(p, r, layer, t)
			budget--
		}
	}
}

func paintEffectLayer(p *ui.Painter, r ui.Rect, layer EffectLayer, t *ui.Theme) {
	if (layer.Scheme == "light" && t.Dark) || (layer.Scheme == "dark" && !t.Dark) {
		return
	}

	switch layer.Type {
	case EffectGradient:
		paintGradientLayer(p, r, layer, t)
	case EffectRadial:
		paintRadialLayer(p, r, layer, t)
	case EffectRect:
		box := resolveLayerBox(r, layer)
		col := resolveLayerColor(layer.Color, selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark), t)
		if col.A > 0 && box.W > 0 && box.H > 0 {
			if layer.Rotate != 0 {
				key := pathCacheKey{kind: pathKindRect, x: box.X, y: box.Y, w: box.W, h: box.H, rotate: layer.Rotate}
				p.FillPath(getOrBuildEffectPath(key), col)
			} else {
				p.Fill(box, col, max(0, layer.Radius))
			}
		}
	case EffectGrid:
		box := resolveLayerBox(r, layer)
		if box.W <= 0 || box.H <= 0 {
			return
		}
		col := resolveLayerColor(layer.Color, selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark), t)
		if col.A == 0 {
			return
		}
		paintGridRects(p, box, layer.Step, layer.Thickness, col)
	case EffectScanlines:
		box := resolveLayerBox(r, layer)
		if box.W <= 0 || box.H <= 0 {
			return
		}
		col := resolveLayerColor(layer.Color, selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark), t)
		if col.A == 0 {
			return
		}
		paintScanlineRects(p, box, layer.Step, layer.Thickness, col)
	case EffectBracket:
		col := resolveLayerColor(layer.Color, selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark), t)
		if col.A == 0 {
			return
		}
		cx, cy := resolveLayerPoint(r, layer)
		paintBracketResolved(p, layer.Anchor, cx, cy, layer.Arm, layer.Thickness, layer.Rotate, col)
	case EffectPetal:
		col := resolveLayerColor(layer.Color, selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark), t)
		if col.A == 0 {
			return
		}
		rx, ry := layer.RX, layer.RY
		if rx <= 0 && ry <= 0 && layer.Radius > 0 {
			rx, ry = layer.Radius, layer.Radius*0.55
		}
		if rx <= 0 || ry <= 0 {
			return
		}
		cx, cy := resolveLayerPoint(r, layer)
		key := pathCacheKey{kind: pathKindPetal, x: cx, y: cy, rx: rx, ry: ry, rotate: layer.Rotate}
		p.FillPath(getOrBuildEffectPath(key), col)
	case EffectSparkle:
		col := resolveLayerColor(layer.Color, selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark), t)
		if col.A == 0 || layer.Radius <= 0 {
			return
		}
		cx, cy := resolveLayerPoint(r, layer)
		key := pathCacheKey{kind: pathKindSparkle, x: cx, y: cy, radius: layer.Radius, rotate: layer.Rotate}
		p.FillPath(getOrBuildEffectPath(key), col)
	}
}

func resolveGradientEndpoints(layer EffectLayer, t *ui.Theme) (fromCol, toCol ui.Color) {
	fromSpec, toSpec := layer.From, layer.To
	if fromSpec == "" && toSpec == "" {
		fromSpec = layer.Color
		toSpec = "transparent"
	}
	baseAlpha := selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark)
	fromAlpha := selectLayerAlpha(layer.FromAlpha, layer.FromAlphaDark, t.Dark)
	if fromAlpha <= 0 {
		fromAlpha = baseAlpha
	}
	toAlpha := selectLayerAlpha(layer.ToAlpha, layer.ToAlphaDark, t.Dark)
	if toAlpha <= 0 {
		toAlpha = baseAlpha
	}
	return resolveLayerColor(fromSpec, fromAlpha, t), resolveLayerColor(toSpec, toAlpha, t)
}

func absDiffU8(a, b uint8) uint8 {
	if a >= b {
		return a - b
	}
	return b - a
}

// needsOklabGradient reports whether Oklab interpolation produces a perceptible
// difference over premultiplied sRGB for a 2-stop gradient.
// When either endpoint is transparent (A == 0), premultiplied Oklab and sRGB
// produce mathematically identical pixels; when endpoints are close shades
// (ΔRGB <= 32), the difference is below 8-bit quantization. Skipping Oklab
// eliminates expensive per-pixel Oklab/sRGB conversions in both GPU shaders and
// CPU rasterization.
func needsOklabGradient(from, to ui.Color) bool {
	if from.A == 0 || to.A == 0 {
		return false
	}
	return absDiffU8(from.R, to.R) > 32 || absDiffU8(from.G, to.G) > 32 || absDiffU8(from.B, to.B) > 32
}

func rectFromCorners(x0, y0, x1, y1 float32) ui.Rect {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func paintGridRects(p *ui.Painter, box ui.Rect, step, thick float32, col ui.Color) {
	if step <= 0 {
		step = 28
	}
	step = max(float32(2), step)
	if thick <= 0 {
		thick = 1
	}
	x1 := box.X + box.W
	y1 := box.Y + box.H
	for x := box.X + step; x < x1; x += step {
		p.Fill(ui.Rect{X: x, Y: box.Y, W: thick, H: box.H}, col, 0)
	}
	for y := box.Y + step; y < y1; y += step {
		p.Fill(ui.Rect{X: box.X, Y: y, W: box.W, H: thick}, col, 0)
	}
}

func paintScanlineRects(p *ui.Painter, box ui.Rect, step, thick float32, col ui.Color) {
	if step <= 0 {
		step = 4
	}
	step = max(float32(2), step)
	if thick <= 0 {
		thick = 1
	}
	y1 := box.Y + box.H
	for y := box.Y; y < y1; y += step {
		p.Fill(ui.Rect{X: box.X, Y: y, W: box.W, H: thick}, col, 0)
	}
}

func paintBracketResolved(p *ui.Painter, anchor EffectAnchor, cx, cy, arm, thick, rotate float32, col ui.Color) {
	if arm <= 0 {
		arm = 16
	}
	if thick <= 0 {
		thick = 1.5
	}
	code := anchorCode(anchor)
	if rotate == 0 {
		sx, sy := anchorSigns(code)
		p.Fill(rectFromCorners(cx, cy, cx+sx*arm, cy+sy*thick), col, 0)
		if arm > thick {
			p.Fill(rectFromCorners(cx, cy+sy*thick, cx+sx*thick, cy+sy*arm), col, 0)
		}
		return
	}
	key := pathCacheKey{kind: pathKindBracket, anchor: code, x: cx, y: cy, arm: arm, thickness: thick, rotate: rotate}
	p.FillPath(getOrBuildEffectPath(key), col)
}

func paintGradientLayer(p *ui.Painter, r ui.Rect, layer EffectLayer, t *ui.Theme) {
	fromCol, toCol := resolveGradientEndpoints(layer, t)
	angle := float32(180)
	if layer.Angle != nil {
		angle = *layer.Angle
	}
	paintGradientResolved(p, r, layer, fromCol, toCol, angle, needsOklabGradient(fromCol, toCol))
}

func paintGradientResolved(p *ui.Painter, r ui.Rect, layer EffectLayer, fromCol, toCol ui.Color, angle float32, oklab bool) {
	if fromCol.A == 0 && toCol.A == 0 {
		return
	}
	box := resolveLayerBox(r, layer)
	if box.W <= 0 || box.H <= 0 {
		return
	}
	p.FillGradient(box, ui.LinearGradient{
		From:  fromCol,
		To:    toCol,
		Angle: angle,
		Oklab: oklab,
	}, max(0, layer.Radius))
}

func paintRadialLayer(p *ui.Painter, r ui.Rect, layer EffectLayer, t *ui.Theme) {
	fromCol, toCol := resolveGradientEndpoints(layer, t)
	if fromCol.A == 0 && toCol.A == 0 {
		return
	}
	stops := [2]ui.GradientStop{
		{Color: fromCol, At: 0},
		{Color: toCol, At: 1},
	}
	paintRadialResolved(p, r, layer, fromCol, toCol, stops[:], needsOklabGradient(fromCol, toCol))
}

func paintRadialResolved(p *ui.Painter, r ui.Rect, layer EffectLayer, fromCol, toCol ui.Color, stops []ui.GradientStop, oklab bool) {
	if fromCol.A == 0 && toCol.A == 0 {
		return
	}
	box := r
	if layer.W.Set || layer.H.Set {
		box = resolveLayerBox(r, layer)
	}
	if box.W <= 0 || box.H <= 0 {
		return
	}
	cx, cy := box.X+box.W*0.5, box.Y+box.H*0.5
	if layer.Anchor != "" || layer.X.Set || layer.Y.Set {
		cx, cy = resolveLayerPoint(box, layer)
	}
	rad := max(float32(0), layer.Radius)
	if rad > 0 && toCol.A == 0 {
		// Pixels outside the circle have alpha 0; tighten the quad to the
		// circle's bounding box (+1 DIP AA margin) intersected with box.
		pad := rad + 1
		x0 := max(box.X, cx-pad)
		y0 := max(box.Y, cy-pad)
		x1 := min(box.X+box.W, cx+pad)
		y1 := min(box.Y+box.H, cy+pad)
		if x1 <= x0 || y1 <= y0 {
			return
		}
		box = ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	center := ui.Point{
		X: (cx - box.X) / box.W,
		Y: (cy - box.Y) / box.H,
	}
	if center == (ui.Point{}) {
		center.X = 0.0001
	}
	p.FillRadialGradient(box, ui.RadialGradient{
		Stops:  stops,
		Center: center,
		Radius: rad,
		Oklab:  oklab,
	}, 0)
}

func selectLayerAlpha(lightAlpha, darkAlpha float32, dark bool) float32 {
	a := lightAlpha
	if dark && darkAlpha > 0 {
		a = darkAlpha
	}
	if a <= 0 {
		return 0
	}
	return min(a, MaxEffectAlpha)
}

func resolveThemeColorSpec(spec string, alpha float32, t *ui.Theme) ui.Color {
	col, ok := lookupEffectBaseColor(spec, t)
	if !ok || col.A == 0 {
		return ui.Transparent
	}
	if alpha > 0 {
		return col.Alpha(min(alpha, 1))
	}
	return col
}

func resolveLayerColor(spec string, alpha float32, t *ui.Theme) ui.Color {
	col := resolveThemeColorSpec(spec, alpha, t)
	if col.A == 0 {
		return ui.Transparent
	}
	maxA := uint8(MaxEffectAlpha * 255)
	if col.A > maxA {
		return col.Alpha(MaxEffectAlpha)
	}
	return col
}

func lookupEffectBaseColor(spec string, t *ui.Theme) (ui.Color, bool) {
	// Fast path for canonical lowercase theme tokens (avoids strings.ToLower scan/alloc).
	switch spec {
	case "", "transparent":
		return ui.Transparent, false
	case "accent":
		return t.Accent, true
	case "text":
		return t.Text, true
	case "text-muted":
		return t.TextMuted, true
	case "border":
		return t.Border, true
	case "bg", "background":
		return t.Background, true
	case "surface":
		return t.Surface, true
	case "surface-hover":
		return t.SurfaceHover, true
	case "surface-pressed":
		return t.SurfacePressed, true
	}
	if spec[0] != '#' {
		switch strings.ToLower(strings.TrimSpace(spec)) {
		case "", "transparent":
			return ui.Transparent, false
		case "accent":
			return t.Accent, true
		case "text":
			return t.Text, true
		case "text-muted":
			return t.TextMuted, true
		case "border":
			return t.Border, true
		case "bg", "background":
			return t.Background, true
		case "surface":
			return t.Surface, true
		case "surface-hover":
			return t.SurfaceHover, true
		case "surface-pressed":
			return t.SurfacePressed, true
		}
	}

	effectColorCache.mu.RLock()
	cached, ok := effectColorCache.entries[spec]
	effectColorCache.mu.RUnlock()
	if ok {
		return cached, true
	}

	parsed, ok := parseManifestColor(spec)
	if !ok {
		return ui.Transparent, false
	}
	effectColorCache.mu.Lock()
	if len(effectColorCache.entries) >= maxCachedEffectEntries {
		clear(effectColorCache.entries)
	}
	effectColorCache.entries[spec] = parsed
	effectColorCache.mu.Unlock()
	return parsed, true
}

func resolveLayerBox(r ui.Rect, layer EffectLayer) ui.Rect {
	x := layer.X.Resolve(r.W)
	y := layer.Y.Resolve(r.H)
	w := layer.W.ResolveOr(r.W, r.W)
	h := layer.H.ResolveOr(r.H, r.H)
	switch layer.Anchor {
	case EffectAnchorTopRight:
		return ui.Rect{X: r.X + r.W - x - w, Y: r.Y + y, W: w, H: h}
	case EffectAnchorBottomLeft:
		return ui.Rect{X: r.X + x, Y: r.Y + r.H - y - h, W: w, H: h}
	case EffectAnchorBottomRight:
		return ui.Rect{X: r.X + r.W - x - w, Y: r.Y + r.H - y - h, W: w, H: h}
	default:
		return ui.Rect{X: r.X + x, Y: r.Y + y, W: w, H: h}
	}
}

func resolveLayerPoint(r ui.Rect, layer EffectLayer) (float32, float32) {
	x := layer.X.Resolve(r.W)
	y := layer.Y.Resolve(r.H)
	switch layer.Anchor {
	case EffectAnchorTopRight:
		return r.X + r.W - x, r.Y + y
	case EffectAnchorBottomLeft:
		return r.X + x, r.Y + r.H - y
	case EffectAnchorBottomRight:
		return r.X + r.W - x, r.Y + r.H - y
	default:
		return r.X + x, r.Y + y
	}
}

func anchorCode(a EffectAnchor) uint8 {
	switch a {
	case EffectAnchorTopRight:
		return 1
	case EffectAnchorBottomLeft:
		return 2
	case EffectAnchorBottomRight:
		return 3
	default:
		return 0
	}
}

func anchorSigns(code uint8) (sx, sy float32) {
	switch code {
	case 1:
		return -1, 1
	case 2:
		return 1, -1
	case 3:
		return -1, -1
	default:
		return 1, 1
	}
}

func getOrBuildEffectPath(key pathCacheKey) *ui.Path {
	effectPathCache.mu.RLock()
	cached, ok := effectPathCache.entries[key]
	effectPathCache.mu.RUnlock()
	if ok {
		return cached
	}

	path := buildEffectPath(key)
	effectPathCache.mu.Lock()
	if existing, exists := effectPathCache.entries[key]; exists {
		effectPathCache.mu.Unlock()
		return existing
	}
	if len(effectPathCache.entries) >= maxCachedEffectEntries {
		clear(effectPathCache.entries)
	}
	effectPathCache.entries[key] = path
	effectPathCache.mu.Unlock()
	return path
}

func rotPt(cx, cy, x, y, cosA, sinA float32) (float32, float32) {
	if cosA == 1 && sinA == 0 {
		return x, y
	}
	dx, dy := x-cx, y-cy
	return cx + dx*cosA - dy*sinA, cy + dx*sinA + dy*cosA
}

func buildEffectPath(key pathCacheKey) *ui.Path {
	path := new(ui.Path)
	cosA, sinA := float32(1), float32(0)
	if key.rotate != 0 {
		rad := float64(key.rotate) * math.Pi / 180
		cosA, sinA = float32(math.Cos(rad)), float32(math.Sin(rad))
	}
	switch key.kind {
	case pathKindGrid:
		x0, x1 := key.x, key.x+key.w
		y0, y1 := key.y, key.y+key.h
		for x := x0 + key.step; x < x1; x += key.step {
			path.MoveTo(x, y0).LineTo(x+key.thickness, y0).LineTo(x+key.thickness, y1).LineTo(x, y1).Close()
		}
		for y := y0 + key.step; y < y1; y += key.step {
			path.MoveTo(x0, y).LineTo(x1, y).LineTo(x1, y+key.thickness).LineTo(x0, y+key.thickness).Close()
		}
	case pathKindScanlines:
		x0, x1 := key.x, key.x+key.w
		for y := key.y; y < key.y+key.h; y += key.step {
			path.MoveTo(x0, y).LineTo(x1, y).LineTo(x1, y+key.thickness).LineTo(x0, y+key.thickness).Close()
		}
	case pathKindRect:
		cx, cy := key.x+key.w*0.5, key.y+key.h*0.5
		x0, y0 := rotPt(cx, cy, key.x, key.y, cosA, sinA)
		x1, y1 := rotPt(cx, cy, key.x+key.w, key.y, cosA, sinA)
		x2, y2 := rotPt(cx, cy, key.x+key.w, key.y+key.h, cosA, sinA)
		x3, y3 := rotPt(cx, cy, key.x, key.y+key.h, cosA, sinA)
		path.MoveTo(x0, y0).LineTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3).Close()
	case pathKindBracket:
		sx, sy := anchorSigns(key.anchor)
		cx, cy := key.x, key.y
		p0x, p0y := rotPt(cx, cy, cx, cy, cosA, sinA)
		p1x, p1y := rotPt(cx, cy, cx+sx*key.arm, cy, cosA, sinA)
		p2x, p2y := rotPt(cx, cy, cx+sx*key.arm, cy+sy*key.thickness, cosA, sinA)
		p3x, p3y := rotPt(cx, cy, cx+sx*key.thickness, cy+sy*key.thickness, cosA, sinA)
		p4x, p4y := rotPt(cx, cy, cx+sx*key.thickness, cy+sy*key.arm, cosA, sinA)
		p5x, p5y := rotPt(cx, cy, cx, cy+sy*key.arm, cosA, sinA)
		path.MoveTo(p0x, p0y).LineTo(p1x, p1y).LineTo(p2x, p2y).LineTo(p3x, p3y).LineTo(p4x, p4y).LineTo(p5x, p5y).Close()
	case pathKindPetal:
		cx, cy := key.x, key.y
		lx, ly := rotPt(cx, cy, cx-key.rx, cy, cosA, sinA)
		tcx, tcy := rotPt(cx, cy, cx, cy-key.ry*1.4, cosA, sinA)
		rx, ry := rotPt(cx, cy, cx+key.rx, cy, cosA, sinA)
		bcx, bcy := rotPt(cx, cy, cx, cy+key.ry*1.4, cosA, sinA)
		path.MoveTo(lx, ly).
			QuadTo(tcx, tcy, rx, ry).
			QuadTo(bcx, bcy, lx, ly).
			Close()
	case pathKindSparkle:
		cx, cy, rad := key.x, key.y, key.radius
		inner := rad * 0.24
		p0x, p0y := rotPt(cx, cy, cx, cy-rad, cosA, sinA)
		c0x, c0y := rotPt(cx, cy, cx+inner, cy-inner, cosA, sinA)
		p1x, p1y := rotPt(cx, cy, cx+rad, cy, cosA, sinA)
		c1x, c1y := rotPt(cx, cy, cx+inner, cy+inner, cosA, sinA)
		p2x, p2y := rotPt(cx, cy, cx, cy+rad, cosA, sinA)
		c2x, c2y := rotPt(cx, cy, cx-inner, cy+inner, cosA, sinA)
		p3x, p3y := rotPt(cx, cy, cx-rad, cy, cosA, sinA)
		c3x, c3y := rotPt(cx, cy, cx-inner, cy-inner, cosA, sinA)
		path.MoveTo(p0x, p0y).
			QuadTo(c0x, c0y, p1x, p1y).
			QuadTo(c1x, c1y, p2x, p2y).
			QuadTo(c2x, c2y, p3x, p3y).
			QuadTo(c3x, c3y, p0x, p0y).
			Close()
	}
	return path
}
