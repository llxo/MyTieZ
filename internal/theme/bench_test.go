package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func BenchmarkPaintEffectsByTheme(b *testing.B) {
	themes := []string{"aurora", "matcha", "cyberpunk", "gold", "sakura", "terminal"}
	for _, id := range themes {
		preset := ByID(id)
		t := preset.ThemeFor(true)
		cs := CompileStyle(&preset, t)

		b.Run(id+"/Steady", func(b *testing.B) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(t)
				c.Root().Background(t.Background)
				if cs.HasGround() {
					c.Root().Draw(func(p *ui.Painter, r ui.Rect) {
						cs.PaintGround(p, r)
					})
				}
				if cs.HasOverlay() {
					ui.Box(c.Key("overlay")).Absolute().Top(0).Right(0).Bottom(0).Left(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
						cs.PaintOverlay(p, r)
					})
				}
			}, 400, 480)
			tt.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.Frame()
			}
		})

		b.Run(id+"/Repaint", func(b *testing.B) {
			toggle := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(t)
				bg := t.Background
				if toggle {
					bg.B ^= 1
				}
				c.Root().Background(bg)
				if cs.HasGround() {
					c.Root().Draw(func(p *ui.Painter, r ui.Rect) {
						cs.PaintGround(p, r)
					})
				}
				if cs.HasOverlay() {
					ui.Box(c.Key("overlay")).Absolute().Top(0).Right(0).Bottom(0).Left(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
						cs.PaintOverlay(p, r)
					})
				}
			}, 400, 480)
			tt.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				toggle = !toggle
				tt.Frame()
			}
		})
	}
}
