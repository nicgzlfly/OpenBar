package main

import (
	"github.com/egoist/mygo/ui"
	"math"
	"slices"
)

// Other selected drawings share the active drawing's pane. Keep IDs, never
// pointers into the drawing slice, since cloning can move that slice.
type reviewGesture struct {
	others                      []int64
	ctrl, moved, cloned, resize bool
	wasSelected                 bool
	originals                   map[int64]int64
	preview                     point
	previewSet                  bool
	width                       float32
}

func (a *application) resetGesture() { a.gesture = reviewGesture{} }
func (a *application) beginGesture(d *drawing, ev ui.PointerEvent) {
	g := &a.gesture
	old := a.selected()
	ctrl := ev.Mods&ui.Cmd != 0
	if old == nil || old.Pane != d.Pane || a.drawingLocked(old) {
		a.resetGesture()
		old = nil
	}
	g.wasSelected = old != nil && (old.ID == d.ID || slices.Contains(g.others, d.ID))
	g.originals = nil
	g.previewSet = false
	if old != nil && old.ID != d.ID {
		if slices.Contains(g.others, d.ID) || ctrl {
			g.others = slices.DeleteFunc(g.others, func(id int64) bool { return id == d.ID })
			g.others = append(g.others, old.ID)
		} else {
			g.others = nil
		}
	}
	g.ctrl, g.moved, g.cloned, g.resize = ctrl, false, false, false
	if d.Kind == "text" && d.ID == a.sel && !ctrl {
		if b, ok := a.textBox[d.ID]; ok && abs32(ev.X-b.X-b.W) <= 7 && abs32(ev.Y-b.Y-b.H/2) <= 8 {
			g.resize = true
			g.width = b.W - 4
		}
	}
}
func (a *application) cloneGroup() {
	g := &a.gesture
	ds := a.set.Drawings[a.symbol]
	if !g.wasSelected {
		g.others = nil
	}
	g.originals = map[int64]int64{}
	copyID := func(id int64) int64 {
		d := a.drawingByID(id)
		if d == nil || a.drawingLocked(d) || !a.visible(d) {
			return 0
		}
		c := cloneDrawing(*d)
		c.ID = a.newID()
		g.originals[c.ID] = id
		ds = append(ds, c)
		return c.ID
	}
	for i, id := range g.others {
		g.others[i] = copyID(id)
	}
	a.sel = copyID(a.sel)
	a.setDrawings(ds)
	g.cloned = true
}
func (a *application) moveGroup(m mapper, d *drawing, x, y float32, mg magnet, shift bool) {
	g := &a.gesture
	dx, dy := x-a.pressX, y-a.pressY
	if shift {
		if abs32(dx) >= abs32(dy) {
			dy = 0
		} else {
			dx = 0
		}
	}
	bars := int(math.Round(float64(dx / m.v.spacing)))
	// Snap the grabbed price, then translate every anchor by the same delta.
	if mg.strength != magnetOff && (!shift || dx == 0) {
		target := a.pressY + dy
		if d.Kind == "hline" || d.Kind == "hray" || d.Kind == "cross" {
			target = m.y(a.orig[0].P) + dy
		}
		dy += m.y(m.snap(a.pressX+dx, target, mg).P) - target
	}
	move := func(dst *drawing, orig []point) {
		copy(dst.Pts, m.move(orig, bars, dy))
		a.alignTranslation(dst, orig)
		for i := range dst.Pts {
			if bars == 0 {
				dst.Pts[i].T = orig[i].T
			}
			if dy == 0 {
				dst.Pts[i].P = orig[i].P
			}
		}
		if dst.Kind == "avwap" {
			clampAVWAPAnchor(dst, m.bars)
		}
	}
	move(d, a.orig)
	g.preview = m.snap(a.pressX+dx, a.pressY+dy, magnet{})
	if d.Kind == "hline" || d.Kind == "hray" || d.Kind == "cross" {
		g.preview.P = d.Pts[0].P
	}
	g.previewSet = true
	for _, id := range g.others {
		other := a.drawingByID(id)
		if other == nil || other.Pane != d.Pane || a.drawingLocked(other) || !a.visible(other) {
			continue
		}
		source := id
		if g.cloned {
			source = g.originals[id]
		}
		for i := range a.dragBefore {
			if a.dragBefore[i].ID == source {
				move(other, a.dragBefore[i].Pts)
				break
			}
		}
	}
}
func (a *application) resizeText(d *drawing, x float32) {
	d.WrapWidth = math.Round(float64(max(32, min(a.plotW, a.gesture.width+x-a.pressX))))
	a.cell.repaintData()
}
