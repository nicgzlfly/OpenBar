package main

import (
	"math/rand/v2"
	"strings"
	"time"

	"candle/lang"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	pickLocate = iota
	pickWindow
	pickPlay
)

func pickerClock(day time.Time, clock string) (time.Time, bool) {
	raw := strings.TrimSpace(clock)
	if len(raw) == 4 && !strings.Contains(raw, ":") {
		raw = raw[:2] + ":" + raw[2:]
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", day.Format("2006-01-02")+" "+raw, day.Location())
	return t, err == nil && (t.Format("15:04") == raw || t.Format("15:04") == "0"+raw)
}

func pickerStamp(t time.Time, zone *time.Location) string {
	return t.In(zone).Format("2006-01-02 15:04")
}

func (a *application) reviewPicker(t *ui.Theme, k palette) {
	zone := a.set.Chart.loc()
	base, err := time.ParseInLocation(gotoLayouts[0], a.gotoText, zone)
	if err != nil {
		base, _ = time.ParseInLocation(gotoLayouts[1], a.gotoText, zone)
	}
	mode := ui.NewSignal(a.reviewMode)

	date := ui.NewSignal(base)
	start := ui.NewSignal(base.Format("15:04"))
	finish := base.Add(time.Hour)
	if a.intervalMs() >= 86400000 {
		finish = base.AddDate(0, 0, 1)
	}
	end := ui.NewSignal(finish.Format("15:04"))

	independent := false
	focusEnd := ui.NewSignal(false)
	lastDate := ui.NewSignal(finish)
	clearError := func() { a.gotoErr = ""; a.publishUI() }
	syncLocate := func() {
		if f, ok := pickerClock(date.Peek(), start.Peek()); ok {
			a.gotoText = pickerStamp(f, zone)
		} else {
			a.gotoText = ""
		}
	}
	choose := func(d time.Time) {
		d = time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, zone)
		if focusEnd.Peek() && mode.Peek() == pickWindow {
			independent = true
			lastDate.Set(d)
		} else {
			date.Set(d)
			syncLocate()
			if !independent {
				next := d
				if v, ok := pickerClock(d, start.Peek()); ok {
					if e, valid := pickerClock(d, end.Peek()); valid && !e.After(v) {
						next = d.AddDate(0, 0, 1)
					}
				}
				lastDate.Set(next)
			}
		}
		clearError()
	}
	submit := func() {
		idx := mode.Peek()
		if idx == pickLocate {
			if a.gotoText == "" {
				a.gotoErr = lang.T("请用 24 小时制输入时间，如 09:30")
				a.publishUI()
				return
			}
			a.submitGoto()
			return
		}
		from, ok := pickerClock(date.Peek(), start.Peek())
		if !ok {
			a.gotoErr = lang.T("请用 24 小时制输入时间，如 09:30")
			a.publishUI()
			return
		}

		a.gotoText = pickerStamp(from, zone)
		if idx == pickWindow {
			until, ok := pickerClock(lastDate.Peek(), end.Peek())
			if !ok {
				a.gotoErr = lang.T("请用 24 小时制输入时间，如 09:30")
				a.publishUI()
				return
			}
			if !until.After(from) {
				a.gotoErr = lang.T("结束时间须晚于开始时间")
				a.publishUI()
				return
			}
			a.reviewEnd = pickerStamp(until, zone)
		}
		a.submitReview(idx == pickPlay)
	}
	calendar := ui.NewSignal(date.Peek())

	if a.reviewMode != pickPlay {
		ui.Segmented(mode, lang.T("日期"), lang.T("自定义区间")).FillEqually().OnChange(func() {
			focusEnd.Set(false)
			calendar.Set(date.Peek())
			clearError()
		}).Label(lang.T("操作"))
	}
	ui.Row().Style(s.Gap(20), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
		reviewCalendar(t, k, calendar, date, lastDate, mode, focusEnd, choose)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(10)).Children(func() {
			muted := func(str string) { ui.Text(str).Style(s.FontSize(12), s.TextColor(t.TextMuted)) }
			ui.DynamicOn(mode.Get, func(idx int) {

				ui.DynamicOn(date.Get, func(d time.Time) { muted(lang.T("图表时间") + " · " + zoneLabel(zone, d)) })
				field := func(isEnd bool, day *ui.Signal[time.Time], val *ui.Signal[string], key, title string) {
					if idx == pickWindow {
						muted(title)
					}
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						activate := func() { focusEnd.Set(isEnd); calendar.Set(day.Peek()) }
						changed := func() {
							activate()
							if !isEnd {
								syncLocate()
							}
							clearError()
						}
						ui.DynamicOn(func() string {
							label := day.Get().Format("2006-01-02")
							return label
						}, func(label string) {
							ui.Button(label).Style(popupButtonStyle(k, func() bool { return idx == pickWindow && focusEnd.Get() == isEnd })).Key(key + "-day").Label(title).Tooltip(title).OnClick(activate)

						})
						step := func(delta int, label string) {
							ui.Button(label).Key(key + label).Style(s.Width(29)).OnClick(func() {
								v, ok := pickerClock(day.Peek(), val.Peek())
								if !ok {
									return
								}
								v = v.Add(time.Duration(delta) * time.Minute)
								if v.Day() != day.Peek().Day() {
									day.Set(v)
									if isEnd {
										independent = true
									}
								}
								val.Set(v.Format("15:04"))
								changed()
							})
						}
						mins := max(1, int(a.intervalMs()/60000))
						if mins >= 1440 {
							mins = 1
						}
						step(-mins, "−")
						in := ui.TextInput(val).OnChange(changed).Placeholder("HH:MM")
						in.Key(key).Style(s.Grow(1), s.MinWidth(64), s.Height(32), s.FontSize(14), s.FontFeatures("tnum"), s.Background(k.field)).Label(title + " HH:MM")
						in.OnSubmit(submit)
						step(mins, "+")
					})
				}
				field(false, date, start, "review-start", lang.T("开始日期"))
				if idx == pickWindow {
					field(true, lastDate, end, "review-end", lang.T("结束日期"))
					ui.DynamicOn(focusEnd.Get, func(b bool) {
						if b {
							muted(lang.T("日历选择结束日"))
						} else {
							muted(lang.T("点结束日期可跨日"))
						}
					})
				}
				if idx == pickPlay && len(a.live()) > 1 {
					jump := func(i int) {
						if i < 1 || i >= len(a.live()) {
							return
						}
						v := time.UnixMilli(a.live()[i].T).In(zone)
						date.Set(v)
						calendar.Set(v)
						start.Set(v.Format("15:04"))
						clearError()
					}
					ui.Button(lang.T("首个可回放点（已加载）")).OnClick(func() { jump(1) })
					ui.Button(lang.T("随机 K 线")).OnClick(func() {
						if n := len(a.live()); n > 1 {
							jump(1 + rand.IntN(n-1))
						}
					})
				}
			})
			message := modelValue(a, func() string { return a.gotoErr })
			ui.DynamicOn(message.Get, func(err string) {
				if err != "" {
					ui.Text(err).Style(s.FontSize(12), s.TextColor(k.down))
				}
			})
		})
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Grow(1))
		ui.Button(lang.T("取消")).Key("goto-cancel").OnClick(func() { a.gotoOpen = false; a.publishUI() })
		ui.DynamicOn(mode.Get, func(idx int) {
			label := []string{lang.T("转到"), lang.T("铺满区间"), lang.T("开始回放")}[idx]
			ui.PrimaryButton(label).Key("goto-go").Label(label).OnClick(submit)
		})
	})
}
