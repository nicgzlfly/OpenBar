package market

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRecoveryRouting(t *testing.T) {
	for _, tc := range []struct {
		mode, want string
		empty      bool
	}{{"", "Q2", false}, {"", "Sina", true}, {"Q1", "", true}, {"Q2", "Q2", false}, {"Sina", "Sina", true}} {
		t.Run(tc.mode+"-"+tc.want, func(t *testing.T) {
			now := time.Now().Truncate(5 * time.Minute)
			seen := ""
			client := backupClient(t, func(req *http.Request) (*http.Response, error) {
				host := req.URL.Host
				body := []byte(`{"chart":{"result":[{"meta":{"regularMarketPrice":7306,"dataGranularity":"5m"},"indicators":{"quote":[{}]}}],"error":null}}`)
				switch host {
				case "query1.finance.yahoo.com":
					seen += "1"
				case "query2.finance.yahoo.com":
					seen += "2"
					if !tc.empty {
						body = chartBody("5m", []int64{now.Unix()}, []float64{100}, []float64{1}, "")
					}
				case "gu.sina.cn":
					seen += "S"
					body = []byte(fmt.Sprintf(`var _x=([{"d":"%s","o":"100","h":"110","l":"90","c":"105","v":"1"}]);`, now.Add(5*time.Minute).In(shanghai).Format("2006-01-02 15:04:05")))
				default:
					t.Fatal(host)
				}
				return backupReply(200, body), nil
			})
			r := Recovery{Yahoo: NewYahoo(client), Mode: tc.mode}
			b, err := r.Klines(context.Background(), "CME:ES", "5m", 0, 1)
			src, note := r.Status()
			if src != tc.want || (err != nil) != (tc.want == "") || (len(b) > 0) != (tc.want != "") {
				t.Fatalf("%s %s %v %v %s", src, note, b, err, seen)
			}
			if tc.mode != "" && strings.Trim(seen, string(seen[0])) != "" {
				t.Fatal(seen)
			}
			if tc.mode == "" && !strings.HasPrefix(seen, "1") {
				t.Fatal(seen)
			}
		})
	}
}

func TestRecoveryGap(t *testing.T) {
	day := time.Now().In(newYork).AddDate(0, 0, -1)
	for day.Weekday() == time.Sunday || day.Weekday() == time.Saturday || usHoliday(day) {
		day = day.AddDate(0, 0, -1)
	}
	d := time.Date(day.Year(), day.Month(), day.Day(), 10, 0, 0, 0, newYork).Unix()
	client := backupClient(t, func(req *http.Request) (*http.Response, error) {
		ts := []int64{d, d + 600}
		if req.URL.Host == "query2.finance.yahoo.com" {
			ts = []int64{d, d + 300, d + 600}
		}
		p := []float64{100, 101, 102}
		return backupReply(200, chartBody("5m", ts, p[:len(ts)], p[:len(ts)], "")), nil
	})
	r := Recovery{Yahoo: NewYahoo(client)}
	b, err := r.Klines(context.Background(), "CME:NQ", "5m", (d+899)*1000, 3)
	if err != nil || len(b) != 3 || b[1].T != (d+300)*1000 {
		t.Fatal(b, err)
	}
}

func TestRecoveryLate(t *testing.T) {
	last := time.Date(2026, 12, 31, 16, 10, 0, 0, newYork)
	if LateBar(last.UnixMilli(), 300000, true, last.Add(48*time.Hour)) {
		t.Fatal("holiday")
	}
	if !LateBar(last.AddDate(0, 0, -1).UnixMilli(), 300000, true, last) {
		t.Fatal("missing session")
	}
}
