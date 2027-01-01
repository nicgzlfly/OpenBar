package main

import (
	"slices"
	"strings"
	"testing"
)

func TestRecoveryMenu(t *testing.T) {
	a := testApp()
	a.open("CME:ES", "5m")
	if a.share == nil || a.share.recovery == nil {
		t.Fatal("no ES recovery")
	}
	before, _, _ := a.klineProfile("CME:ES")
	a.loading, a.bars, a.stream = false, fakeBars(300, 300000), live
	tt := newTester(a, true)
	tt.Resize(1700, 850)
	tt.Frame()
	tt.Frame()
	for _, label := range tt.Texts() {
		if !strings.Contains(label, "数据滞后") {
			continue
		}
		box, ok := tt.Find(label)
		if !ok {
			continue
		}
		tt.ClickAt(testPoint(box.X+4, box.Y+5))
		tt.Frame()
		for _, item := range []string{"强制刷新", "✓ Yahoo Query1", "Yahoo Query2", "新浪期货"} {
			if !slices.Contains(tt.Menu(), item) {
				t.Fatalf("missing %s in %v", item, tt.Menu())
			}
		}
		if slices.Contains(tt.Menu(), "自动切换") {
			t.Fatal("unexpected automatic mode")
		}
		if err := tt.ChooseMenuItem("Yahoo Query2"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.share.recovery.Mode != "Q2" {
			t.Fatal("manual selection did not restart feed")
		}
		after, _, _ := a.klineProfile("CME:ES")
		if before == after {
			t.Fatal("cache collision")
		}
		file := t.TempDir() + "/settings.json"
		if err := saveSettings(file, a.set); err != nil {
			t.Fatal(err)
		}
		next := testAppFrom(loadSettings(file))
		next.open("CME:ES", "15m")
		if next.share.recovery.Mode != "Q2" {
			t.Fatal("choice lost on restart")
		}
		next.open("CME:NQ", "5m")
		if next.share.recovery.Mode != "Q1" {
			t.Fatal("symbol choices mixed")
		}
		return
	}
	t.Fatalf("missing stale indicator %v", tt.Texts())
}
