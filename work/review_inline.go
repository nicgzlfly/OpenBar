package main

import (
	"candle/lang"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strconv"
)

// Use the same price, bar and modifier rules before pressing as during placement.
func (a *application) previewAnchor(m mapper, x, y float32) (point, bool) {
	if a.tool == "brush" || (a.tool == "" && a.creating == nil && !(a.drag == dragDrawing && a.handle >= 0)) || len(m.bars) == 0 {
		return point{}, false
	}
	flip, shift := false, false
	if a.chartContext != nil {
		mods := a.chartContext.Modifiers()
		flip = mods&ui.Cmd != 0
		shift = mods&ui.Shift != 0
	}
	if d := a.creating; d != nil {
		if d.Kind == "brush" || !a.inPane(d, m) {
			return point{}, false
		}
		if shift && a.stage > 0 && (d.Kind == "path" || a.stage == 1 && angled(d.Kind)) {
			return a.alignPoint(m.angleSnap(d.Pts[a.stage-1], x, y), m.pane), true
		}
	}
	if a.drag == dragDrawing && a.handle >= 0 {
		d := a.selected()
		if d == nil || d.Kind == "brush" || !a.inPane(d, m) {
			return point{}, false
		}
		if shift && a.handle < 2 && angled(d.Kind) {
			return a.alignPoint(m.angleSnap(d.Pts[1-a.handle], x, y), m.pane), true
		}
	}
	return m.snap(x, y, a.magnet(flip)), true
}
func (a *application) previewXY(x, y float32) (float32, float32) {
	if y >= 0 && y < a.plotH {
		m := a.mapper()
		if pt, ok := a.previewAnchor(m, x, y); ok {
			return m.xy(pt)
		}
	}
	return x, y
}

func (a *application) inlineNote(d *drawing, k palette) {
	cl := a.cell
	id := strconv.FormatInt(d.ID, 10)
	value := ui.NewSignal(d.Text)
	type bounds struct{ x, y, w, h, size float32 }
	pos := modelValue(a, func() (b bounds) {
		a.on(cl, func() {
			m, ok := a.mapperOf(d)
			if !ok || len(d.Pts) == 0 {
				b.x = -2000
				return
			}
			x, y := m.xy(d.Pts[len(d.Pts)-1])
			size := float32(textSize(d))
			if x < 0 || x > m.w || y < 0 || y > m.h {
				b.x = -2000
				return
			}
			w := min(m.w, max(180, min(420, float32(len([]rune(d.Text))+4)*size)))
			h := min(m.h, max(50, size*2+18))
			if d.Kind == "callout" {
				x -= w / 2
			} else {
				x -= 7
			}
			b = bounds{max(0, min(x, m.w-w)), m.top + max(0, min(y-size*.75-6, m.h-h)), w, h, size}
		})
		return
	})
	in := ui.TextArea(value).Lines(2, 8).Placeholder(lang.T("文字")).OnChange(func() {
		a.on(cl, func() {
			if a.selected() != d || a.drawingLocked(d) {
				return
			}
			a.remember("text:" + id)
			d.Text = value.Peek()
			a.save()
			cl.repaintData()
		})
	}).OnSubmit(func() { cl.inlineID = 0; cl.sel = 0; a.publishUI() })
	in.Key("drawing-text-"+id).Label(lang.T("文字内容")).Style(s.Position(s.Absolute), s.Left(func() float32 { return pos.Get().x }), s.Top(func() float32 { return pos.Get().y }), s.Width(func() float32 { return pos.Get().w }), s.MaxHeight(220), s.Padding(5, 6), s.FontSize(float32(textSize(d))), s.Background(k.bg), s.TextColor(drawColor(d, k)), s.BorderColor(k.accent), s.BorderWidth(1), s.Radius(3))
	if a.editText {
		in.Focus()
		a.editText = false
	}
}
