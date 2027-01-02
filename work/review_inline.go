package main

import (
	"candle/lang"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strconv"
	"strings"
)

// Use the same price, bar and modifier rules before pressing as during placement.
func (a *application) previewAnchor(m mapper, x, y float32) (point, bool) {
	if a.drag == dragDrawing && a.gesture.previewSet {
		return a.gesture.preview, true
	}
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
			if reviewLine(d.Kind) {
				left, top := m.xy(d.Pts[0])
				if d.Kind == "hline" {
					left = 0
				}
				if d.Kind == "hline" || d.Kind == "hray" {
					x = m.w
				}
				if left > x {
					left, x = x, left
					top, y = y, top
				}
				f := map[int]float32{textLeft: 0, textCenter: .5, textRight: 1}[textH(d)]
				x, y = left+(x-left)*f, top+(y-top)*f
				x = max(0, min(m.w, x))
			}
			size := float32(textSize(d))
			if x < 0 || x > m.w || y < 0 || y > m.h {
				b.x = -2000
				return
			}
			var widest float32
			for _, line := range strings.Split(d.Text, "\n") {
				var lineW float32
				for _, r := range line {
					if r < 128 {
						lineW += size * .62
					} else {
						lineW += size
					}
				}
				widest = max(widest, lineW)
			}
			w := min(m.w, max(48, widest+22))
			if d.WrapWidth > 0 {
				w = min(m.w, float32(d.WrapWidth)+14)
			}
			if reviewLine(d.Kind) {
				if textH(d) == textRight {
					x -= w - 4
				} else if textH(d) == textCenter {
					x -= w / 2
				}
				if textV(d) == textAbove {
					y -= size + 5
				} else if textV(d) == textBelow {
					y += size + 5
				}
			}
			h := min(m.h, min(220, float32(1+strings.Count(d.Text, "\n"))*size*1.4+14))
			if d.Kind == "callout" {
				x -= w / 2
			} else {
				x -= 7
			}
			b = bounds{max(0, min(x, m.w-w)), m.top + max(0, min(y-h/2, m.h-h)), w, h, size}
		})
		return
	})
	in := ui.TextArea(value).Lines(1, 10).Placeholder(lang.T("文字")).OnChange(func() {
		a.on(cl, func() {
			if a.selected() != d || a.drawingLocked(d) {
				return
			}
			a.remember("text:" + id)
			d.Text = value.Peek()
			a.save()
			cl.repaintData()
		})
	}).OnSubmit(func() { a.on(cl, func() { a.finishBlankNote(); cl.inlineID = 0; cl.sel = 0; a.publishUI() }) })
	in.Key("drawing-text-"+id).Label(lang.T("文字内容")).Style(s.Position(s.Absolute), s.Left(func() float32 { return pos.Get().x }), s.Top(func() float32 { return pos.Get().y }), s.Width(func() float32 { return pos.Get().w }), s.MaxHeight(220), s.Padding(5, 6), s.FontSize(float32(textSize(d))), s.Background(k.bg), s.TextColor(textColor(d, drawColor(d, k))), s.BorderColor(k.accent), s.BorderWidth(1), s.Radius(3))
	if a.editText {
		in.Focus()
		a.editText = false
	}
}

// Only discard a freshly placed, never filled text object. Clearing older
// annotations remains an explicit user edit.
func (a *application) finishBlankNote() {
	if a.inlineID == 0 || a.inlineID != a.justDrawn || a.sel != a.inlineID {
		return
	}
	if d := a.selected(); d != nil && d.Kind == "text" && strings.TrimSpace(d.Text) == "" && !a.drawingLocked(d) {
		a.deleteSelected()
	}
}
