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
		tt.RightClickAt(testPoint(box.X+4, box.Y+5))
		tt.Frame()
		for _, item := range []string{"强制刷新并补缺", "Yahoo Query1", "Yahoo Query2", "新浪期货"} {
			if !slices.Contains(tt.Menu(), item) {
				t.Fatalf("missing %s in %v", item, tt.Menu())
			}
		}
		if err := tt.ChooseMenuItem("Yahoo Query2"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.share.recovery.Mode != "Q2" {
			t.Fatal("manual selection did not restart feed")
		}
		return
	}
	t.Fatalf("missing stale indicator %v", tt.Texts())
}
