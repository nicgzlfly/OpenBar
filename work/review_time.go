package main

import (
	"candle/lang"
	"strings"
	"time"
)

func (a *application) reviewRange(from, until int64) {
	a.pendingFit = ""
	a.gotoAt, a.reviewUntil = from, until
	if !a.loading && a.plotW > 0 && len(a.bars) > 0 {
		a.seekDate()
		a.syncChart()
		a.cell.repaintData()
	}
	a.publishUI()
}

// Resolve the session from the bar under the context menu, even on a chart
// whose local calendar date changes during the US cash session.
func (a *application) fitCashDay(x float32) {
	bars, _ := a.displayBars()
	if len(bars) == 0 || a.plotW <= 0 {
		return
	}
	i := min(max(int(a.view.index(x, a.plotW, len(bars))+.5), 0), len(bars)-1)
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		a.notify(err.Error(), "")
		return
	}
	a.reviewRange(cashWindow(bars[i].T, ny))
}

func (a *application) submitReview(play bool) {
	defer a.publishUI()
	parse := func(s string) (int64, bool) {
		for _, l := range gotoLayouts {
			if t, e := time.ParseInLocation(l, strings.TrimSpace(s), a.set.Chart.loc()); e == nil {
				return t.UnixMilli(), true
			}
		}
		return 0, false
	}
	start, ok := parse(a.gotoText)
	if !ok {
		a.gotoErr = lang.T("请输入开始日期和时间，例如 2026-12-02 09:30")
		return
	}
	if !play {
		end, ok := parse(a.reviewEnd)
		if !ok || end <= start {
			a.gotoErr = lang.T("结束时间须晚于开始时间，请包含日期")
			return
		}
		a.gotoOpen = false
		a.reviewRange(start, end)
		return
	}
	if a.loading || a.replay.restoring() || len(a.live()) < 2 {
		a.gotoErr = lang.T("请等待图表载入")
		return
	}
	if start > a.live()[len(a.live())-1].T {
		a.gotoErr = lang.T("所选时刻之后没有可回放的 K 线")
		return
	}
	// Keep the same trade protection as the built-in replay API.
	for _, c := range a.cells[:a.shownCells()] {
		if r := &c.replay; r.active && r.lead == nil && (c == a.cell || c == a.replay.lead || !a.set.Sync.OwnReplay) && r.sim.lockedAt() != 0 {
			a.gotoErr = lang.T("已有模拟交易，请先结束本轮回放再跳转")
			return
		}
	}
	hidden := a.replay.controlsHidden
	target := a.cell
	for _, c := range a.cells[:a.shownCells()] {
		if r := &c.replay; r.active && r.lead == nil && (c == target || c == target.replay.lead || !a.set.Sync.OwnReplay) {
			a.on(c, a.exitReplay)
		}
	}
	a.gotoOpen = false
	a.gotoAt, a.reviewUntil = 0, 0
	a.replayFrom(start)
	a.replay.controlsHidden = hidden
}
