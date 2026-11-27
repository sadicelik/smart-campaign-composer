package send

import "math"

// MinTestSample is the sent count each variant needs before a winner is named.
// shortcut: demo-scale; real SMS tests want thousands per variant and a fixed test window.
const MinTestSample = 100

// ZTest compares B's click rate with A's (two-proportion z-test, pooled).
// lift is B's rate relative to A's (0.6 = 60% better); p is two-sided.
func ZTest(sentA, clickA, sentB, clickB int) (lift, p float64, verdict string) {
	verdict = "not significant yet"
	if sentA == 0 || sentB == 0 {
		return 0, 1, verdict
	}
	ra, rb := float64(clickA)/float64(sentA), float64(clickB)/float64(sentB)
	if ra > 0 {
		lift = (rb - ra) / ra
	}
	pool := float64(clickA+clickB) / float64(sentA+sentB)
	se := math.Sqrt(pool * (1 - pool) * (1/float64(sentA) + 1/float64(sentB)))
	if se == 0 {
		return lift, 1, verdict
	}
	p = math.Erfc(math.Abs(rb-ra) / se / math.Sqrt2)
	if p < 0.05 && sentA >= MinTestSample && sentB >= MinTestSample {
		verdict = "A wins"
		if rb > ra {
			verdict = "B wins"
		}
	}
	return lift, p, verdict
}
