package market

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// Recovery belongs to one chart subscription, never the global Yahoo cooldown.
type Recovery struct {
	Yahoo
	Mode         string
	mu           sync.Mutex
	source, note string
	retry        time.Time
	latest       int64
}

func Recoverable(sym, iv string) bool {
	i, ok := ParseInterval(iv)
	return ok && (sym == "CME:ES" || sym == "CME:NQ") && i.Intraday() && i.Ms() >= 60000
}

func (r *Recovery) Status() (string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.source, r.note
}

// Only count expected slots. Never synthesize a candle, including on a holiday.
func expectedSlot(ms int64, rth bool) bool {
	n := time.UnixMilli(ms).In(newYork)
	w := n.Weekday()
	if w == time.Saturday || usHoliday(n) || halfDay(n) && n.Hour() >= 13 {
		return false
	}
	if rth {
		return w != time.Sunday && InRTH(ms)
	}
	return n.Hour() != 17 && !(w == time.Friday && n.Hour() >= 17 || w == time.Sunday && n.Hour() < 18)
}

func LateBar(last, step int64, rth bool, now time.Time) bool {
	if last <= 0 || step <= 0 {
		return false
	}
	// Allow the feed delay and one interval, and ignore scheduled closures.
	end := now.Add(-15 * time.Minute).UnixMilli()
	for t := end; t >= last+step && t >= end-8*86400000; t -= min(step, 900000) {
		if expectedSlot(t, rth) {
			return true
		}
	}
	return false
}

func holes(b []Bar, step int64, rth bool) int {
	if step <= 0 || step > 3600000 {
		return 0
	}
	count := 0
	for j := 1; j < len(b); j++ {
		for t := b[j-1].T + step; t < b[j].T && t <= b[j-1].T+8*86400000; t += step {
			if expectedSlot(t, rth) {
				count++
			}
		}
	}
	return count
}

func (r *Recovery) page(ctx context.Context, src, sym, iv string, end int64, n int) ([]Bar, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	y := r.Yahoo
	if src == "Sina" {
		if y.Backup == nil || !y.Backup.Has(sym) {
			return nil, fmt.Errorf("unavailable")
		}
		return y.backup().Klines(ctx, sym, iv, end, n)
	}
	if src == "Q2" {
		y.Base = "https://query2.finance.yahoo.com"
	}
	// Bound polling to a few days. A tiny request outside RTH must
	// not expand to the entire intraday retention window every five seconds.
	if end == 0 && n <= 4 {
		in, _ := InstrumentOf(sym)
		if plan, ok := y.plan(in, iv); ok && plan.size() <= 3600000 {
			now := time.Now()
			from := now.Add(-4 * day).UnixMilli()
			bars, err := y.chart(ctx, in, plan.src, from/1000, now.Add(time.Minute).Unix(), plan.prepost)
			if err != nil {
				return nil, err
			}
			if plan.keep != nil {
				bars = slices.DeleteFunc(bars, func(b Bar) bool { return !plan.keep(b.T) })
			}
			if plan.group > 1 {
				bars = groupBars(bars, plan.group, plan.src.ms, plan.start, from)
			}
			return bars[max(0, len(bars)-n):], nil
		}
	}
	return y.klines(ctx, sym, iv, end, n)
}

func (r *Recovery) Klines(ctx context.Context, sym, iv string, end int64, n int) ([]Bar, error) {
	if !Recoverable(sym, iv) || n <= 0 {
		return r.Yahoo.Klines(ctx, sym, iv, end, n)
	}
	i, _ := ParseInterval(iv)
	r.mu.Lock()
	active, retry, latest := r.source, r.retry, r.latest
	r.mu.Unlock()
	order := []string{"Q1", "Q2", "Sina"}
	if i.Ms()%300000 != 0 {
		order = order[:2]
	}
	if r.Mode != "" {
		order = []string{r.Mode}
	} else if active != "" && time.Now().Before(retry) {
		for j, s := range order {
			if s == active {
				copy(order[1:j+1], order[:j])
				order[0] = active
				break
			}
		}
	}
	var best []Bar
	var chosen string
	var reasons []string
	missing := 0
	failed := 0
	for _, src := range order {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		b, err := r.page(ctx, src, sym, iv, end, n)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			failed++
			reasons = append(reasons, src+" "+err.Error())
			continue
		}
		if len(b) == 0 {
			reasons = append(reasons, src+" 空数据")
			continue
		}
		tail := b[len(b)-1].T
		if end == 0 && tail < latest {
			reasons = append(reasons, src+" 数据回退")
			continue
		}
		gap := holes(b, i.Ms(), r.RTH)
		// Replace a gapped page only with actual bars covering the same period.
		if best == nil || tail > best[len(best)-1].T || tail == best[len(best)-1].T && gap < missing && len(b) >= len(best) {
			best, chosen, missing = b, src, gap
		}
		if end == 0 && LateBar(tail, i.Ms(), r.RTH, time.Now()) {
			reasons = append(reasons, src+" 数据滞后")
			continue
		}
		if gap > 0 {
			reasons = append(reasons, fmt.Sprintf("%s 疑似缺 %d 根", src, gap))
			continue
		}
		if chosen == src {
			break
		}
	}
	note := strings.Join(reasons, " · ")
	if end == 0 {
		r.mu.Lock()
		if len(best) > 0 && best[len(best)-1].T >= r.latest {
			r.latest = best[len(best)-1].T
			if chosen != r.source || !time.Now().Before(r.retry) {
				r.retry = time.Now().Add(3 * time.Minute)
			}
			r.source = chosen
		}
		if note != "" || chosen == "Q1" || chosen != active {
			r.note = note
		}
		r.mu.Unlock()
		if len(best) == 0 {
			return nil, fmt.Errorf("%s: %s", sym, note)
		}
	}
	if len(best) == 0 && end > 0 && failed == len(order) {
		return nil, fmt.Errorf("%s", note)
	}
	return best, nil
}

func (r *Recovery) Stream(ctx context.Context, sym, iv string, fn func(Bar, bool, int64)) error {
	if !Recoverable(sym, iv) {
		return r.Yahoo.Stream(ctx, sym, iv, fn)
	}
	i, _ := ParseInterval(iv)
	r.mu.Lock()
	last := r.latest
	r.mu.Unlock()
	wait := r.Every
	if wait <= 0 {
		wait = 5 * time.Second
	}
	for {
		n := 4
		if last > 0 && LateBar(last, i.Ms(), r.RTH, time.Now()) {
			n = min(1500, 4+int((time.Now().UnixMilli()-last)/i.Ms()))
		}
		b, err := r.Klines(ctx, sym, iv, 0, n)
		if err != nil {
			return err
		}
		if n == 4 && last > 0 && b[len(b)-1].T > last+i.Ms() && holes([]Bar{{T: last}, b[len(b)-1]}, i.Ms(), r.RTH) > 0 && b[0].T > last+i.Ms() {
			b, err = r.Klines(ctx, sym, iv, 0, min(1500, int((b[len(b)-1].T-last)/i.Ms())+2))
			if err != nil {
				return err
			}
		}
		for j, v := range b {
			if last == 0 && j < len(b)-2 || last > 0 && v.T < last {
				continue
			}
			fn(v, false, time.Now().UnixMilli())
		}
		last = b[len(b)-1].T
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}
