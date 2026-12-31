package main

import (
	"fmt"
	"strings"
	"time"

	"candle/lang"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	pickLocate = iota
	pickPlay
	pickWindow
)

func pickerClock(day time.Time, clock string) (time.Time, bool) {
	raw := strings.TrimSpace(clock)
	if len(raw) == 4 && !strings.Contains(raw, ":") {
		raw = raw[:2] + ":" + raw[2:]
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", day.Format("2006-01-02")+" "+raw, day.Location())
	return t, err == nil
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
	intraday := a.intervalMs() < 86400000
	ny, _ := time.LoadLocation("America/New_York")
	cash := intraday && ny != nil && strings.HasPrefix(a.symbol, "CME:")
	initial := pickLocate
	if a.replay.active || a.replay.picking {
		initial = pickPlay
	}
	mode := ui.NewSignal(initial)
	loc := zone
	if cash {
		loc = ny
	}
	date := ui.NewSignal(base.In(loc))
	start := ui.NewSignal(base.In(loc).Format("15:04"))
	end := ui.NewSignal(base.In(loc).Add(time.Hour).Format("15:04"))
	if cash {
		start.Set("09:30")
		end.Set("16:00")
	}
	locate := ui.NewSignal(base.In(loc).Format("15:04"))
	independent := false
	focusEnd := ui.NewSignal(false)
	lastDate := ui.NewSignal(date.Peek())
	if !cash {
		lastDate.Set(base.Add(time.Hour))
	}
	clearError := func() { a.gotoErr = ""; a.publishUI() }
	syncLocate := func() {
		if f, ok := pickerClock(date.Peek(), locate.Peek()); ok {
			a.gotoText = pickerStamp(f, zone)
		} else {
			a.gotoText = ""
		}
	}
	choose := func(d time.Time) {
		d = time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, loc)
		if focusEnd.Peek() && mode.Peek() == pickWindow {
			independent = true
			lastDate.Set(d)
		} else {
			date.Set(d)
			syncLocate()
			if !independent {
				lastDate.Set(d)
			}
		}
		clearError()
	}
	submit := func() {
		idx := mode.Peek()
		if idx == pickLocate {
			a.submitGoto()
			return
		}
		from, ok := pickerClock(date.Peek(), start.Peek())
		if !ok {
			a.gotoErr = lang.T("请用 24 小时制输入时间，如 09:30")
			a.publishUI()
			return
		}
		defer syncLocate()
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

	ui.Segmented(mode, lang.T("定位"), lang.T("回放"), lang.T("时间区间")).FillEqually().OnChange(func() {
		focusEnd.Set(false)
		calendar.Set(date.Peek())
		clearError()
	}).Label(lang.T("操作"))
	ui.Row().Style(s.Gap(20), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
		ui.Calendar(calendar).Browse().OnChoose(choose).Label(lang.T("日期"))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(10)).Children(func() {
			muted := func(str string) { ui.Text(str).Style(s.FontSize(12), s.TextColor(t.TextMuted)) }
			ui.DynamicOn(mode.Get, func(idx int) {
				clock := start
				if idx == pickLocate {
					clock = locate
				}
				ui.DynamicOn(date.Get, func(d time.Time) {
					if cash {
						muted(lang.T("纽约时间") + " · " + zoneLabel(loc, d))
					} else {
						muted(lang.T("图表时间") + " · " + zoneLabel(zone, d))
					}
				})
				field := func(isEnd bool, day *ui.Signal[time.Time], val *ui.Signal[string], key, title string) {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						activate := func() { focusEnd.Set(isEnd); calendar.Set(day.Peek()) }
						changed := func() {
							activate()
							if idx == pickLocate {
								syncLocate()
							}
							clearError()
						}
						ui.DynamicOn(func() string {
							label := day.Get().Format("2006-01-02")
							if idx == pickWindow {
								if isEnd {
									label = "②  " + label
								} else {
									label = "①  " + label
								}
							}
							return label
						}, func(label string) {
							ui.Button(label).Key(key + "-day").Label(title).Tooltip(title).OnClick(activate)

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
						step(-5, "−")
						in := ui.TextInput(val).OnChange(changed).Placeholder("HH:MM")
						in.Key(key).Style(s.Grow(1), s.MinWidth(64), s.Height(32), s.FontSize(14), s.FontFeatures("tnum"), s.Background(k.field)).Label(title + " HH:MM")
						in.OnSubmit(submit)
						step(5, "+")
					})
				}
				field(false, date, clock, "review-start", lang.T("开始日期"))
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
				if cash {
					ui.DynamicOn(focusEnd.Get, func(b bool) {
						times := []string{"09:30", "10:15", "10:30"}
						target := clock
						if b && idx == pickWindow {
							times = []string{"11:00", "12:00", "16:00"}
							target = end
						}
						ui.Row().Style(s.Gap(5)).Children(func() {
							for _, v := range times {
								ui.Button(v).Key("preset-" + v).OnClick(func() {
									target.Set(v)
									if idx == pickLocate {
										syncLocate()
									}
									clearError()
								})
							}
						})
					})
				}
				ui.DynamicOn(func() string {
					f, ok := pickerClock(date.Get(), clock.Get())
					if !ok {
						return ""
					}
					desc := f.In(zone).Format("01/02 15:04")
					if idx == pickWindow {
						e, ok := pickerClock(lastDate.Get(), end.Get())
						if !ok {
							return ""
						}
						desc += " – " + e.In(zone).Format("01/02 15:04")
					}
					return fmt.Sprintf("%s  %s", zoneLabel(zone, f), desc)
				}, func(str string) { muted(str) })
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
			label := []string{lang.T("转到"), lang.T("开始回放"), lang.T("铺满区间")}[idx]
			ui.PrimaryButton(label).Key("goto-go").Label(label).OnClick(submit)
		})
	})
}
