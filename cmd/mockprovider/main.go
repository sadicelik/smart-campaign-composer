// Command mockprovider runs the fake SMS/email provider. Faults are tuned with env vars.
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/sadicelik/smart-campaign-composer/internal/mockprovider"
)

func main() {
	cfg := mockprovider.Config{
		FailRate:      envFloat("FAIL_RATE", 0.05),
		RateLimitRate: envFloat("RATE_LIMIT_RATE", 0.05),
		TimeoutRate:   envFloat("TIMEOUT_RATE", 0.02),
		TimeoutSleep:  time.Duration(envFloat("TIMEOUT_SLEEP_MS", 5000)) * time.Millisecond,
		LatencyMin:    time.Duration(envFloat("LATENCY_MIN_MS", 20)) * time.Millisecond,
		LatencyMax:    time.Duration(envFloat("LATENCY_MAX_MS", 200)) * time.Millisecond,
		MaxRPS:        int(envFloat("MAX_RPS", 100)),
		Seed:          uint64(envFloat("SEED", float64(time.Now().UnixNano()%1e9))),
		ClickRate:     envFloat("CLICK_RATE", 0),
		ClickDelayMin: time.Duration(envFloat("CLICK_DELAY_MIN_MS", 1000)) * time.Millisecond,
		ClickDelayMax: time.Duration(envFloat("CLICK_DELAY_MAX_MS", 20000)) * time.Millisecond,
	}
	addr := ":" + envStr("PORT", "9090")
	log.Printf("mock provider on %s %+v", addr, cfg)
	log.Fatal(http.ListenAndServe(addr, mockprovider.New(cfg)))
}

func envStr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envFloat(k string, def float64) float64 {
	v, err := strconv.ParseFloat(os.Getenv(k), 64)
	if err != nil {
		return def
	}
	return v
}
