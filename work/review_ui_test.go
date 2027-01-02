package main

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestReviewES(t *testing.T) {
	a := testApp()
	a.open("CME:ES", "5m")
	a.set.Chart.Zone = "Asia/Shanghai"
	a.loading, a.atStart, a.plotW = false, true, 1560
	a.bars = fakeBars(81, 300000)
	t0 := time.Date(2026, 12, 8, 14, 30, 0, 0, time.UTC)
	for i := range a.bars {
		a.bars[i].T = t0.Add(time.Duration(i) * 5 * time.Minute).UnixMilli()
	}
	if p := a.alignPoint(point{P: 7255.21}, 0); p.P != 7255.25 {
		t.Fatal(p)
	}
	if p := a.alignPoint(point{P: 7255.21}, 1); p.P != 7255.21 {
		t.Fatal(p)
	}
	if d := a.newDrawing("text", 1, 1); d.Text != "" {
		t.Fatal(d.Text)
	}
	a.fitCashDay(990)
	if a.view.spacing != 20 || a.view.offset != -3 {
		t.Fatal(a.view)
	}
	a.gotoText, a.reviewEnd = "2026-12-08 23:00", "2026-12-09 03:00"
	a.submitReview(false)
	if a.view.spacing != 32.5 || a.view.offset != -27 {
		t.Fatal(a.view)
	}
	a.gotoText = "2026-12-08 23:15"
	a.submitReview(true)
	if !a.replay.active || len(a.bars) != 9 {
		t.Fatalf("bars %d, %s", len(a.bars), a.gotoErr)
	}
	a.replay.controlsHidden = true
	if !a.replayTransport(a.cell).hidden {
		t.Fatal("toolbar visible")
	}
	a.gotoText = "2026-12-09 00:00"
	a.submitReview(true)
	if !a.replay.controlsHidden {
		t.Fatal("lost hidden toolbar")
	}
	if len(a.bars) != 18 {
		t.Fatal(len(a.bars))
	}
}

func TestReviewTextInput(t *testing.T) {
	a, tt := drawApp(t)
	click(t, tt, "文字")
	clickPlot(tt, a, 300, 200)
	tt.Frame()
	tt.Type("突破")
	tt.Frame()
	tt.Frame()
	if got := drawings(a)[0].Text; got != "突破" {
		t.Fatalf("text: %q", got)
	}
}

func TestReviewControlMenu(t *testing.T) {
	a, tt := drawApp(t)
	a.cutAt(len(a.bars) - 24)
	tt.Frame()
	tt.Frame()
	choose := func(s string) {
		t.Helper()
		tt.RightClickAt(testPoint(400, 300))
		tt.Frame()
		if err := tt.ChooseMenuItem(s); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
	}
	choose("显示回放控制栏")
	if !a.replay.active || !a.replay.controlsHidden {
		t.Fatal("not hidden")
	}
	if _, ok := tt.Find("退出回放"); ok {
		t.Fatal("still rendered")
	}
	if !a.replayStep(1) {
		t.Fatal("hidden controls blocked stepping")
	}
	choose("显示回放控制栏")
	if _, ok := tt.Find("退出回放"); !ok {
		t.Fatal("did not restore")
	}
	choose("自定义区间")
	if !a.gotoOpen {
		t.Fatal("missing time dialog")
	}
	click(t, tt, "自定义区间")
	if _, ok := tt.Find("铺满区间"); !ok {
		t.Fatal("missing fit action")
	}
}

func TestReviewTickCursorAndLines(t *testing.T) {
	a := testApp()
	a.open("CME:ES", "5m")
	a.bars = fakeBars(600, 300000)
	a.loading, a.atStart = false, true
	tt := newTester(a, true)
	tt.Frame()
	m := a.mapper()
	for j := 0; j < 120; j++ {
		y := float32(100) + float32(j)*0.37
		a.findCross(a.cell, 200, y, true)
		want := m.snap(200, y, magnet{}).P
		if a.cross.price != want || want*4 != float64(int64(want*4)) {
			t.Fatalf("ES cursor=%v anchor=%v", a.cross.price, want)
		}
	}
	a.addHLine(7255.21)
	d := drawings(a)[0]
	if d.Pts[0].P != 7255.25 {
		t.Fatal(d.Pts)
	}
	copy, ok := a.duplicate(d)
	if !ok || copy.Pts[0].P*4 != float64(int64(copy.Pts[0].P*4)) {
		t.Fatal(copy.Pts)
	}
}

func TestReviewPicker(t *testing.T) {
	a := testApp()
	a.open("CME:ES", "5m")
	a.set.Chart.Zone = "Asia/Shanghai"
	a.loading, a.atStart = false, true
	a.bars = fakeBars(3*81, 300000)
	for i := range a.bars {
		a.bars[i].T = time.Date(2026, 12, 7+i/81, 14, 30+(i%81)*5, 0, 0, time.UTC).UnixMilli()
	}
	tt := newTester(a, false)
	a.cutAt(140)
	tt.Frame()
	tt.Frame()
	a.openGoto()
	tt.Frame()
	tt.Frame()
	shot(t, tt, "picker-date")
	click(t, tt, "自定义区间")
	shot(t, tt, "picker-window")
	click(t, tt, "取消")
	click(t, tt, "选择回放日期")
	shot(t, tt, "picker-play")
	if !tt.HasText("图表时间 · UTC+8") {
		t.Fatal("expected chart time")
	}
	click(t, tt, "随机 K 线")
	click(t, tt, "首个可回放点（已加载）")
	click(t, tt, "开始日期 HH:MM")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2315")
	tt.Frame()
	click(t, tt, "开始回放")
	if a.gotoOpen || !a.replay.active || len(a.bars)%81 != 9 {
		t.Fatalf("expected nine completed bars at 10:15, got %d: %s", len(a.bars), a.gotoErr)
	}
}

func TestReviewClockDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 3, 8, 12, 0, 0, 0, ny)
	if _, ok := pickerClock(day, "02:30"); ok {
		t.Fatal("nonexistent time")
	}
	if v, ok := pickerClock(day, "0930"); !ok || v.UTC().Hour() != 13 {
		t.Fatal(v)
	}
}

func TestReviewInlineMultiline(t *testing.T) {
	a, tt := drawApp(t)
	click(t, tt, "文字")
	clickPlot(tt, a, 300, 200)
	tt.Frame()
	tt.Type("突破")
	tt.Key(0, ui.KeyEnter)
	tt.Type("等待回测")
	tt.Frame()
	tt.Frame()
	if got := drawings(a)[0].Text; got != "突破\n等待回测" {
		t.Fatalf("Enter in note: %q", got)
	}
	shot(t, tt, "inline-edit")
	clickPlot(tt, a, 590, 380)
	tt.Frame()
	shot(t, tt, "inline-finished")
	clickPlot(tt, a, 312, 201)
	if _, ok := tt.Find("文字内容"); ok || a.sel == 0 {
		t.Fatal("single click must select without editing")
	}
	wx, wy := win(a, 312, 201)
	tt.ClickCount(testPoint(wx, wy), 2)
	tt.Frame()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("继续")
	tt.Frame()
	tt.Frame()
	if got := drawings(a)[0].Text; got != "继续" {
		t.Fatalf("double click to edit: %q", got)
	}
}

func TestReviewDragNote(t *testing.T) {
	a, tt := drawApp(t)
	click(t, tt, "文字")
	clickPlot(tt, a, 300, 200)
	tt.Type("拖动文字")
	tt.Frame()
	tt.Frame()
	clickPlot(tt, a, 580, 360)
	orig := drawings(a)[0].Pts[0]
	clickPlot(tt, a, 318, 201)
	x, y := win(a, 318, 201)
	tt.Drag(testPoint(x, y), testPoint(x+90, y+55))
	tt.Frame()
	if d := drawings(a)[0]; d.Pts[0] == orig || d.Text != "拖动文字" || a.inlineID != 0 {
		t.Fatal("drag must move note without editing")
	}
}

func TestReviewSnapBeforePress(t *testing.T) {
	for _, strong := range []bool{false, true} {
		a, tt := drawApp(t)
		tt.Frame()
		tt.Frame()
		a.set.Magnet = true
		a.set.StrongMagnet = strong
		a.tool = "trend"
		m := a.mapper()
		i := a.hoverBar(300, 200, true)
		x, y := m.x(m.bars[i].T), m.y(m.bars[i].L)+6
		if strong {
			y += 40
		}
		wx, wy := win(a, x, y)
		tt.MoveTo(testPoint(wx, wy))
		tt.Frame()
		before := a.cross
		if before.price != reviewRound(m.bars[i].L, m.tick) {
			t.Fatalf("expected low before click, got %v vs %v", before.price, m.bars[i].L)
		}
		shot(t, tt, "magnet-before")
		clickPlot(tt, a, x, y)
		if a.creating == nil || a.creating.Pts[0].P != before.price || a.creating.Pts[0].T != before.t {
			t.Fatal("preview differs from placed point")
		}
	}
}
