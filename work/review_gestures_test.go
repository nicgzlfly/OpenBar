package main

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestReviewGroupAndCopy(t *testing.T) {
	a, tt := drawApp(t)
	for _, y := range []float32{200, 310} {
		a.pickTool("trend")
		clickPlot(tt, a, 250, y)
		clickPlot(tt, a, 550, y)
	}
	clickPlot(tt, a, 600, 440)
	clickPlot(tt, a, 400, 200)
	tt.HoldModifiers(ui.Cmd)
	clickPlot(tt, a, 400, 310)
	tt.HoldModifiers(0)
	if len(a.gesture.others) != 1 {
		t.Fatalf("Ctrl selection: %v", a.gesture.others)
	}
	old := cloneDrawings(drawings(a))
	x, y := win(a, 400, 310)
	tt.HoldModifiers(ui.Shift)
	tt.Drag(testPoint(x, y), testPoint(x+9, y+45))
	tt.HoldModifiers(0)
	for i, d := range drawings(a) {
		if d.Pts[0].T != old[i].Pts[0].T || d.Pts[0].P == old[i].Pts[0].P {
			t.Fatalf("vertical move %d: %+v", i, d.Pts)
		}
	}
	a.undoDrawings()
	tt.Frame()
	for i, d := range drawings(a) {
		if d.Pts[0] != old[i].Pts[0] {
			t.Fatal("group undo")
		}
	}
	tt.HoldModifiers(ui.Cmd | ui.Shift)
	tt.Drag(testPoint(x, y), testPoint(x+85, y+8))
	tt.HoldModifiers(0)
	tt.Frame()
	ds := drawings(a)
	if len(ds) != 3 || ds[2].ID == ds[1].ID || ds[2].Pts[0].T == old[1].Pts[0].T || ds[2].Pts[0].P != old[1].Pts[0].P || ds[1].Pts[0] != old[1].Pts[0] {
		t.Fatalf("copy %+v", ds)
	}
	a.undoDrawings()
	if len(drawings(a)) != 2 {
		t.Fatal("undo copy")
	}
}
func TestReviewLineNoteAndStats(t *testing.T) {
	a, tt := drawApp(t)
	a.pickTool("trend")
	clickPlot(tt, a, 250, 260)
	clickPlot(tt, a, 540, 175)
	click(t, tt, "线上文字")
	tt.Frame()
	tt.Type("MM")
	tt.Frame()
	tt.Frame()
	d := a.selected()
	if d == nil || d.Text != "MM" {
		t.Fatal("line text")
	}
	shot(t, tt, "r8-line")
	d.OmitStats = [5]bool{true, true, true, true, false}
	if lines := a.reviewStats(a.mapper(), d, 23); len(lines) != 1 || lines[0] != "23.0°" {
		t.Fatal(lines)
	}
}
func TestReviewFibShortcutAndNotes(t *testing.T) {
	a, tt := drawApp(t)
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyF)
	tt.Frame()
	if a.tool != "fib" {
		t.Fatalf("Alt F: %s", a.tool)
	}
	clickPlot(tt, a, 240, 340)
	clickPlot(tt, a, 550, 170)
	d := a.selected()
	d.Levels[3].Note = "50% 回调"
	if !strings.Contains(fibText(d, d.Levels[3], 120, 2), "50% 回调") {
		t.Fatal("missing fib note")
	}
	a.openDrawing(d.ID)
	tt.Frame()
	tt.Frame()
	shot(t, tt, "r8-fib")
}
func TestReviewResizeAndSmallText(t *testing.T) {
	a, tt := drawApp(t)
	click(t, tt, "文字")
	clickPlot(tt, a, 300, 240)
	tt.Type("突破回踩等待确认再次入场")
	tt.Frame()
	tt.Frame()
	for _, size := range []string{"10", "8", "6"} {
		click(t, tt, "文字大小")
		click(t, tt, size)
	}
	if textSize(a.selected()) != 6 {
		t.Fatal("small text")
	}
	clickPlot(tt, a, 650, 350)
	clickPlot(tt, a, 314, 240)
	if a.selected() == nil {
		t.Fatal("note not selectable")
	}
	r := a.textBox[a.sel]
	x, y := win(a, r.X+r.W, r.Y+r.H/2)
	tt.Drag(testPoint(x, y), testPoint(x+50, y))
	tt.Frame()
	if a.selected().WrapWidth <= float64(r.W) {
		t.Fatal("width drag")
	}
	a.undoDrawings()
	tt.Frame()
	if a.selected().WrapWidth != 0 {
		t.Fatal("width undo")
	}
}
