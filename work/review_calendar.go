package main

import (
	"candle/lang"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strconv"
	"time"
)

func reviewCalendar(t *ui.Theme, k palette, calendar, start, end *ui.Signal[time.Time], mode *ui.Signal[int], focusEnd *ui.Signal[bool], choose func(time.Time)) {
	monthOf := func(d time.Time) time.Time { return time.Date(d.Year(), d.Month(), 1, 12, 0, 0, 0, d.Location()) }
	month := ui.NewSignal(monthOf(calendar.Peek()))
	ui.Watch(calendar.Get, func(d, _ time.Time) { month.Set(monthOf(d)) })
	type state struct {
		month, active, from, to time.Time
		window                  bool
	}
	ui.Column().Style(s.Width(238), s.Gap(4)).Children(func() {
		ui.DynamicOn(func() state {
			return state{month.Get(), calendar.Get(), start.Get(), end.Get(), mode.Get() == pickWindow}
		}, func(v state) {
			m := v.month
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				nav := func(label string, n int) {
					ui.Button(label).Style(s.Width(30), s.Height(30)).OnClick(func() { month.Set(m.AddDate(0, n, 0)) })
				}
				nav("«", -12)
				nav("‹", -1)
				title := m.Format("January 2006")
				if lang.Chinese() {
					title = m.Format("2006年1月")
				}
				ui.Box().Style(s.Grow(1), s.Align(s.Center)).Children(func() { ui.Text(title).Style(s.FontSize(14), s.TextColor(t.Text)) })
				nav("›", 1)
				nav("»", 12)
			})
			days := []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
			if lang.Chinese() {
				days = []string{"日", "一", "二", "三", "四", "五", "六"}
			}
			ui.Row().Children(func() {
				for _, day := range days {
					ui.Box().Style(s.Width(34), s.Height(23), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text(day).Style(s.FontSize(12), s.TextColor(t.TextMuted)) })
				}
			})
			first := m.AddDate(0, 0, -int(m.Weekday()))
			key := func(d time.Time) string { return d.Format("2006-01-02") }
			today := key(time.Now().In(m.Location()))
			for row := range 6 {
				ui.Row().Children(func() {
					for col := range 7 {
						d := first.AddDate(0, 0, row*7+col)
						stamp := key(d)
						ink := t.Text
						b := ui.ButtonBase().Key("day-"+stamp).Label(stamp).Style(s.Width(34), s.Height(30), s.Align(s.Center), s.Justify(s.Center), s.Radius(6), s.Hover(s.Background(k.hover)))
						if d.Month() != m.Month() {
							ink = t.TextMuted
						}
						if stamp == today {
							b.Style(s.BorderWidth(1), s.BorderColor(k.accent))
						}
						if stamp == key(v.active) || v.window && (stamp == key(v.from) || stamp == key(v.to)) {
							b.Style(s.Background(k.accent))
							ink = s.RGBA(255, 255, 255, 1)
						} else if v.window && stamp > key(v.from) && stamp < key(v.to) {
							b.Style(s.Background(k.accent.Alpha(.14)), s.Radius(0))
						}
						b.Children(func() { ui.Text(strconv.Itoa(d.Day())).Style(s.FontFeatures("tnum"), s.FontSize(13), s.TextColor(ink)) })
						b.OnClick(func() {
							calendar.Set(d)
							month.Set(monthOf(d))
							choose(d)
							if v.window {
								if !focusEnd.Peek() {
									focusEnd.Set(true)
									calendar.Set(end.Peek())
								} else {
									focusEnd.Set(false)
									calendar.Set(start.Peek())
								}
							}
						})
					}
				})
			}
		})
	})
}
