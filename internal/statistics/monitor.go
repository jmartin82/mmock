package statistics

import (
	"net/http"
	"net/url"
	"os"
	"time"
)

type NullableMonitor struct{}

func NewNullableMonitor() Monitor {
	return &NullableMonitor{}
}

func (stats *NullableMonitor) Increment(string) {
}

func (stats *NullableMonitor) Close() {
}

// StatHat's ingest API is offline, so the old hard-coded call no longer
// records anything. The endpoint and key are now configuration: any
// StatHat-compatible EZ endpoint works (for example https://api.ezstat.dev/ez).
// With either variable unset, usage stats are simply not sent.
type StatsHatMonitor struct {
	endpoint string
	key      string
}

var statsClient = &http.Client{Timeout: 2 * time.Second}

func NewStatsHatMonitor() Monitor {
	endpoint := os.Getenv("MMOCK_STATS_ENDPOINT")
	key := os.Getenv("MMOCK_STATS_KEY")
	if endpoint == "" || key == "" {
		return &NullableMonitor{}
	}
	return &StatsHatMonitor{endpoint: endpoint, key: key}
}

func (stats *StatsHatMonitor) Increment(metric string) {
	go func() {
		resp, err := statsClient.PostForm(stats.endpoint, url.Values{
			"ezkey": {stats.key}, "stat": {metric}, "count": {"1"},
		})
		if err == nil {
			resp.Body.Close()
		}
	}()
}

func (stats *StatsHatMonitor) Close() {
}
