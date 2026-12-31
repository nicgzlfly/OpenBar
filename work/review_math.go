package main

import (
	"math"
	"time"
)

func reviewRound(price, tick float64) float64 {
	if tick <= 0 || math.IsNaN(tick) || math.IsInf(tick, 0) {
		return price
	}
	return math.Round(price/tick) * tick
}

// Fit [first,end) to the viewport, whose offset counts bars from the last.
func reviewFrame(n, first, end int, width, floor, ceiling float32) (float32, float32) {
	step := min(max(width/float32(end-first), floor), ceiling)
	return step, float32(end-n) + (width/step-float32(end-first))/2
}

func cashWindow(ms int64, ny *time.Location) (int64, int64) {
	y, m, d := time.UnixMilli(ms).In(ny).Date()
	return time.Date(y, m, d, 9, 30, 0, 0, ny).UnixMilli(), time.Date(y, m, d, 16, 0, 0, 0, ny).UnixMilli()
}
