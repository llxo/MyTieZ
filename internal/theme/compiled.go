package theme

import "github.com/egoist/mygo/ui"

type compiledShadow struct {
	x, y, blur, spread float32
	color              ui.Color
}

type compiledEffectLayer struct {
	layer   EffectLayer
	col     ui.Color
	fromCol ui.Color
	toCol   ui.Color
	angle   float32
	oklab   bool
	stops   [2]ui.GradientStop
}

// CompiledStyle caches pre-resolved Card, Chrome, and Effect rendering state for
// a specific (Preset, *ui.Theme) pair so hot UI build and paint paths perform
// zero color-string parsing, zero mutex lookups, and zero gradient stop slice
// allocations per frame.
type CompiledStyle struct {
	// Card tokens
	cardHasGradient       bool
	cardGradRest          ui.LinearGradient
	cardGradHover         ui.LinearGradient
	cardGradSelected      ui.LinearGradient
	cardHasCustomWidths   bool
	cardBorderWidths      [4]float32
	cardBorderWidth       float32
	cardDashed            bool
	cardHasBorderGradient bool
	cardBorderGrad        ui.LinearGradient
	cardShadowRest        compiledShadow
	cardShadowHover       compiledShadow
	cardShadowPressed     compiledShadow
	cardHasInsetShadow    bool
	cardInsetShadow       compiledShadow

	// Chrome tokens
	chromeBorderWidth       float32
	chromeRestBg            ui.Color
	chromeRestBorder        ui.Color
	chromeHoverBg           ui.Color
	chromeHoverBorder       ui.Color
	chromeSearchBg          ui.Color
	chromeSearchBorder      ui.Color
	chromeSearchFocusBorder ui.Color
	chromeHasBorderGradient bool
	chromeBorderGrad        ui.LinearGradient
	chromeHasInsetShadow    bool
	chromeInsetShadow       compiledShadow
	chromeHasActiveGlow     bool
	chromeActiveGlow        compiledShadow
	chromeActiveGlowHover   compiledShadow

	// Effects
	groundLayers  []compiledEffectLayer
	overlayLayers []compiledEffectLayer
}

// CompileStyle pre-resolves preset against t into an immutable CompiledStyle.
func CompileStyle(preset *Preset, t *ui.Theme) *CompiledStyle {
	cs := &CompiledStyle{
		cardBorderWidth:   1,
		chromeBorderWidth: 1,
	}
	if preset == nil || t == nil {
		return cs
	}

	// Pre-resolve CardStyle.
	card := preset.Card
	if card != nil {
		if card.Gradient != nil {
			cs.cardHasGradient = true
			rest := resolveCardGradient(card.Gradient, t)
			cs.cardGradRest = rest

			hov := rest
			hov.From = hov.From.Mix(t.SurfaceHover, 0.35)
			hov.To = hov.To.Mix(t.SurfaceHover, 0.35)
			hov.Oklab = needsOklabGradient(hov.From, hov.To)
			cs.cardGradHover = hov

			sel := rest
			sel.From = sel.From.Mix(t.Accent, 0.10)
			sel.To = sel.To.Mix(t.Accent, 0.10)
			sel.Oklab = needsOklabGradient(sel.From, sel.To)
			cs.cardGradSelected = sel
		}
		if card.HasCustomBorderWidths() {
			cs.cardHasCustomWidths = true
			cs.cardBorderWidths = card.BorderWidths
		} else if card.BorderWidth != nil {
			cs.cardBorderWidth = max(0, *card.BorderWidth)
		}
		cs.cardDashed = card.BorderStyle == "dashed"
		if card.BorderGradient != nil && (cs.cardHasCustomWidths || cs.cardBorderWidth > 0) {
			cs.cardHasBorderGradient = true
			cs.cardBorderGrad = resolveBorderGradient(card.BorderGradient, t)
		}
		if card.Shadow != nil {
			cs.cardShadowRest = makeCompiledShadow(card.Shadow, t, false, false, false, true)
			cs.cardShadowHover = makeCompiledShadow(card.Shadow, t, true, false, false, true)
			cs.cardShadowPressed = makeCompiledShadow(card.Shadow, t, false, true, false, true)
		} else {
			cs.cardShadowRest = compiledShadow{0, 4, 12, 0, ui.RGBA(0, 0, 0, defaultCardShadowAlpha(t, false, false, false))}
			cs.cardShadowHover = compiledShadow{0, 4, 12, 0, ui.RGBA(0, 0, 0, defaultCardShadowAlpha(t, true, false, false))}
			cs.cardShadowPressed = compiledShadow{0, 4, 12, 0, ui.RGBA(0, 0, 0, defaultCardShadowAlpha(t, false, true, false))}
		}
		if card.InsetShadow != nil {
			cs.cardHasInsetShadow = true
			cs.cardInsetShadow = makeCompiledShadow(card.InsetShadow, t, false, false, false, false)
		}
	} else {
		cs.cardShadowRest = compiledShadow{0, 4, 12, 0, ui.RGBA(0, 0, 0, defaultCardShadowAlpha(t, false, false, false))}
		cs.cardShadowHover = compiledShadow{0, 4, 12, 0, ui.RGBA(0, 0, 0, defaultCardShadowAlpha(t, true, false, false))}
		cs.cardShadowPressed = compiledShadow{0, 4, 12, 0, ui.RGBA(0, 0, 0, defaultCardShadowAlpha(t, false, true, false))}
	}

	// Pre-resolve ChromeStyle.
	ch := preset.Chrome
	cs.chromeBorderWidth = ch.EffectiveBorderWidth()
	cs.chromeRestBg, cs.chromeRestBorder = ch.RestColors(t)
	cs.chromeHoverBg, cs.chromeHoverBorder = ch.HoverColors(t)
	cs.chromeSearchBg, cs.chromeSearchBorder = ch.SearchColors(t, false)
	_, cs.chromeSearchFocusBorder = ch.SearchColors(t, true)
	if ch != nil {
		if ch.BorderGradient != nil {
			cs.chromeHasBorderGradient = true
			cs.chromeBorderGrad = resolveBorderGradient(ch.BorderGradient, t)
		}
		if ch.InsetShadow != nil {
			cs.chromeHasInsetShadow = true
			cs.chromeInsetShadow = makeCompiledShadow(ch.InsetShadow, t, false, false, false, false)
		}
		if ch.ActiveGlow != nil {
			cs.chromeHasActiveGlow = true
			cs.chromeActiveGlow = makeCompiledShadow(ch.ActiveGlow, t, false, false, true, true)
			cs.chromeActiveGlowHover = makeCompiledShadow(ch.ActiveGlow, t, true, false, true, true)
		}
	}

	// Pre-resolve Effect layers.
	if preset.Effects.HasGround() {
		budget := MaxEffectLayers
		for _, layer := range builtinGroundLayers(preset.Effects.Ground) {
			if budget <= 0 {
				break
			}
			if cl, ok := compileEffectLayer(layer, t); ok {
				cs.groundLayers = append(cs.groundLayers, cl)
			}
			budget--
		}
		for _, layer := range preset.Effects.Layers {
			if budget <= 0 {
				break
			}
			if layer.effectiveStage() == EffectStageGround {
				if cl, ok := compileEffectLayer(layer, t); ok {
					cs.groundLayers = append(cs.groundLayers, cl)
				}
				budget--
			}
		}
	}

	if preset.Effects.HasOverlay() {
		budget := MaxEffectLayers
		if preset.Effects.Scanlines {
			if cl, ok := compileEffectLayer(builtinScanlinesLayer, t); ok {
				cs.overlayLayers = append(cs.overlayLayers, cl)
			}
			budget--
		}
		for _, layer := range preset.Effects.Layers {
			if budget <= 0 {
				break
			}
			if layer.effectiveStage() == EffectStageOverlay {
				if cl, ok := compileEffectLayer(layer, t); ok {
					cs.overlayLayers = append(cs.overlayLayers, cl)
				}
				budget--
			}
		}
	}

	return cs
}

func makeCompiledShadow(cs *CardShadow, t *ui.Theme, hovered, pressed, selected, allowHover bool) compiledShadow {
	x, y, blur, spread, col := resolveCardShadow(cs, t, hovered, pressed, selected, allowHover)
	return compiledShadow{x: x, y: y, blur: blur, spread: spread, color: col}
}

func compileEffectLayer(layer EffectLayer, t *ui.Theme) (compiledEffectLayer, bool) {
	if (layer.Scheme == "light" && t.Dark) || (layer.Scheme == "dark" && !t.Dark) {
		return compiledEffectLayer{}, false
	}
	cl := compiledEffectLayer{layer: layer}
	switch layer.Type {
	case EffectGradient:
		cl.fromCol, cl.toCol = resolveGradientEndpoints(layer, t)
		if cl.fromCol.A == 0 && cl.toCol.A == 0 {
			return compiledEffectLayer{}, false
		}
		cl.angle = 180
		if layer.Angle != nil {
			cl.angle = *layer.Angle
		}
		cl.oklab = needsOklabGradient(cl.fromCol, cl.toCol)
		return cl, true
	case EffectRadial:
		cl.fromCol, cl.toCol = resolveGradientEndpoints(layer, t)
		if cl.fromCol.A == 0 && cl.toCol.A == 0 {
			return compiledEffectLayer{}, false
		}
		cl.oklab = needsOklabGradient(cl.fromCol, cl.toCol)
		cl.stops = [2]ui.GradientStop{
			{Color: cl.fromCol, At: 0},
			{Color: cl.toCol, At: 1},
		}
		return cl, true
	default:
		cl.col = resolveLayerColor(layer.Color, selectLayerAlpha(layer.Alpha, layer.AlphaDark, t.Dark), t)
		if cl.col.A == 0 {
			return compiledEffectLayer{}, false
		}
		return cl, true
	}
}

// HasGround reports whether any ground effect layer is active for the compiled theme/scheme.
func (cs *CompiledStyle) HasGround() bool {
	return cs != nil && len(cs.groundLayers) > 0
}

// HasOverlay reports whether any overlay effect layer is active for the compiled theme/scheme.
func (cs *CompiledStyle) HasOverlay() bool {
	return cs != nil && len(cs.overlayLayers) > 0
}

// PaintGround draws pre-resolved ground effect layers with zero allocations.
func (cs *CompiledStyle) PaintGround(p *ui.Painter, r ui.Rect) {
	if cs == nil || p == nil || r.W <= 0 || r.H <= 0 || len(cs.groundLayers) == 0 {
		return
	}
	for i := range cs.groundLayers {
		paintCompiledEffectLayer(p, r, &cs.groundLayers[i])
	}
}

// PaintOverlay draws pre-resolved overlay effect layers with zero allocations.
func (cs *CompiledStyle) PaintOverlay(p *ui.Painter, r ui.Rect) {
	if cs == nil || p == nil || r.W <= 0 || r.H <= 0 || len(cs.overlayLayers) == 0 {
		return
	}
	for i := range cs.overlayLayers {
		paintCompiledEffectLayer(p, r, &cs.overlayLayers[i])
	}
}

func paintCompiledEffectLayer(p *ui.Painter, r ui.Rect, cl *compiledEffectLayer) {
	layer := cl.layer
	switch layer.Type {
	case EffectGradient:
		paintGradientResolved(p, r, layer, cl.fromCol, cl.toCol, cl.angle, cl.oklab)
	case EffectRadial:
		paintRadialResolved(p, r, layer, cl.fromCol, cl.toCol, cl.stops[:], cl.oklab)
	case EffectRect:
		box := resolveLayerBox(r, layer)
		if box.W > 0 && box.H > 0 {
			if layer.Rotate != 0 {
				key := pathCacheKey{kind: pathKindRect, x: box.X, y: box.Y, w: box.W, h: box.H, rotate: layer.Rotate}
				p.FillPath(getOrBuildEffectPath(key), cl.col)
			} else {
				p.Fill(box, cl.col, max(0, layer.Radius))
			}
		}
	case EffectGrid:
		box := resolveLayerBox(r, layer)
		if box.W > 0 && box.H > 0 {
			paintGridRects(p, box, layer.Step, layer.Thickness, cl.col)
		}
	case EffectScanlines:
		box := resolveLayerBox(r, layer)
		if box.W > 0 && box.H > 0 {
			paintScanlineRects(p, box, layer.Step, layer.Thickness, cl.col)
		}
	case EffectBracket:
		cx, cy := resolveLayerPoint(r, layer)
		paintBracketResolved(p, layer.Anchor, cx, cy, layer.Arm, layer.Thickness, layer.Rotate, cl.col)
	case EffectPetal:
		rx, ry := layer.RX, layer.RY
		if rx <= 0 && ry <= 0 && layer.Radius > 0 {
			rx, ry = layer.Radius, layer.Radius*0.55
		}
		if rx <= 0 || ry <= 0 {
			return
		}
		cx, cy := resolveLayerPoint(r, layer)
		key := pathCacheKey{kind: pathKindPetal, x: cx, y: cy, rx: rx, ry: ry, rotate: layer.Rotate}
		p.FillPath(getOrBuildEffectPath(key), cl.col)
	case EffectSparkle:
		if layer.Radius <= 0 {
			return
		}
		cx, cy := resolveLayerPoint(r, layer)
		key := pathCacheKey{kind: pathKindSparkle, x: cx, y: cy, radius: layer.Radius, rotate: layer.Rotate}
		p.FillPath(getOrBuildEffectPath(key), cl.col)
	}
}

// ApplyCard styles a clipboard card using pre-resolved gradients, borders, and shadows.
func (cs *CompiledStyle) ApplyCard(card ui.Element, t *ui.Theme, bg, borderColor ui.Color, hovered, pressed, selected, dragOver bool) {
	if !pressed && cs.cardHasGradient {
		switch {
		case selected:
			card.LinearGradient(cs.cardGradSelected)
		case hovered:
			card.LinearGradient(cs.cardGradHover)
		default:
			card.LinearGradient(cs.cardGradRest)
		}
	} else {
		card.Background(bg)
	}

	if cs.cardDashed {
		card.BorderStyle(ui.BorderDashed)
	}

	if dragOver || selected {
		if cs.cardHasCustomWidths {
			w := cs.cardBorderWidths
			card.BorderWidth(w[0], w[1], w[2], w[3]).BorderColor(t.Accent)
		} else {
			card.Border(max(1.5, cs.cardBorderWidth), t.Accent)
		}
	} else {
		if cs.cardHasCustomWidths {
			w := cs.cardBorderWidths
			card.BorderWidth(w[0], w[1], w[2], w[3]).BorderColor(borderColor)
		} else if cs.cardBorderWidth > 0 {
			card.Border(cs.cardBorderWidth, borderColor)
		}
		if cs.cardHasBorderGradient {
			card.BorderLinearGradient(cs.cardBorderGrad)
		}
	}

	var sh compiledShadow
	switch {
	case pressed:
		sh = cs.cardShadowPressed
	case selected || hovered:
		sh = cs.cardShadowHover
	default:
		sh = cs.cardShadowRest
	}
	card.Shadow(sh.x, sh.y, sh.blur, sh.spread, sh.color)

	if cs.cardHasInsetShadow {
		ish := cs.cardInsetShadow
		card.InsetShadow(ish.x, ish.y, ish.blur, ish.spread, ish.color)
	}
}

// CardFadeColor returns the opaque background color near the bottom of a card
// so overflowing text previews can fade smoothly without a GPU clip mask.
func (cs *CompiledStyle) CardFadeColor(t *ui.Theme, bg ui.Color, hovered, pressed, selected bool) ui.Color {
	col := bg
	if cs != nil && !pressed && cs.cardHasGradient {
		g := cs.cardGradRest
		switch {
		case selected:
			g = cs.cardGradSelected
		case hovered:
			g = cs.cardGradHover
		}
		if len(g.Stops) > 0 {
			col = sampleGradientStops(g.Stops, 0.75)
		} else {
			col = g.From.Mix(g.To, 0.75)
		}
	}
	if col.A < 255 {
		if t != nil && t.Background.A > 0 {
			under := t.Background
			under.A = 255
			over := col
			over.A = 255
			col = under.Mix(over, float32(col.A)/255)
		}
		col.A = 255
	}
	return col
}

func sampleGradientStops(stops []ui.GradientStop, at float32) ui.Color {
	if len(stops) == 1 || at <= stops[0].At {
		return stops[0].Color
	}
	for i := 0; i < len(stops)-1; i++ {
		a, b := stops[i], stops[i+1]
		if at <= b.At {
			span := b.At - a.At
			if span <= 0 {
				return b.Color
			}
			return a.Color.Mix(b.Color, (at-a.At)/span)
		}
	}
	return stops[len(stops)-1].Color
}

// ChromeBorderWidth returns the pre-resolved chrome border width.
func (cs *CompiledStyle) ChromeBorderWidth() float32 {
	return cs.chromeBorderWidth
}

// ChromeRestColors returns pre-resolved resting background and border colors.
func (cs *CompiledStyle) ChromeRestColors() (bg, border ui.Color) {
	return cs.chromeRestBg, cs.chromeRestBorder
}

// ChromeHoverColors returns pre-resolved hovered background and border colors.
func (cs *CompiledStyle) ChromeHoverColors() (bg, border ui.Color) {
	return cs.chromeHoverBg, cs.chromeHoverBorder
}

// ChromeSearchColors returns pre-resolved search bar background and border colors.
func (cs *CompiledStyle) ChromeSearchColors(focused bool) (bg, border ui.Color) {
	if focused {
		return cs.chromeSearchBg, cs.chromeSearchFocusBorder
	}
	return cs.chromeSearchBg, cs.chromeSearchBorder
}

// ApplyChromeDecorations applies pre-resolved border gradient, inset highlight, and active glow.
func (cs *CompiledStyle) ApplyChromeDecorations(el ui.Element, borderW float32, borderCol ui.Color, active, hovered, solidBorder bool) {
	if borderW > 0 {
		el.Border(borderW, borderCol)
		if cs.chromeHasBorderGradient && !solidBorder {
			el.BorderLinearGradient(cs.chromeBorderGrad)
		}
	}
	if cs.chromeHasInsetShadow {
		ish := cs.chromeInsetShadow
		el.InsetShadow(ish.x, ish.y, ish.blur, ish.spread, ish.color)
	}
	if cs.chromeHasActiveGlow && active {
		g := cs.chromeActiveGlow
		if hovered {
			g = cs.chromeActiveGlowHover
		}
		el.Shadow(g.x, g.y, g.blur, g.spread, g.color)
	}
}
