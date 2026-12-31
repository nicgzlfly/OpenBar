package main

import (
	"math"
	"testing"
	"time"
)

func TestReviewTick(t *testing.T) {
	for _, v := range [][3]float64{{7255.03, .25, 7255}, {7255.21, .25, 7255.25}, {7255.47, .25, 7255.50}, {-3.14, .25, -3.25}, {1.20136, .0001, 1.2014}, {1.2, 0, 1.2}} {
		if math.Abs(reviewRound(v[0], v[1])-v[2]) > 1e-9 {
			t.Fatal(v)
		}
	}
}
func TestReviewRange(t *testing.T) {
	s, o := reviewFrame(300, 100, 178, 1560, 1, 100)
	if s != 20 || o != -122 {
		t.Fatal(s, o)
	}
	s, o = reviewFrame(78, 0, 78, 1560, 1, 100)
	if s != 20 || o != 0 {
		t.Fatal(s, o)
	}
}
func TestReviewDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for m, h := range map[time.Month]int{time.January: 14, time.July: 13} {
		a, b := cashWindow(time.Date(2026, m, 9, 17, 0, 0, 0, time.UTC).UnixMilli(), ny)
		if time.UnixMilli(a).UTC().Hour() != h || (b-a) != 78*300000 {
			t.Fatal(a, b)
		}
	}
}
