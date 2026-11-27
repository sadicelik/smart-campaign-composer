package send

import (
	"math"
	"testing"
)

func TestZTest(t *testing.T) {
	lift, p, verdict := ZTest(1000, 50, 1000, 80)
	if math.Abs(p-0.0068) > 0.001 || verdict != "B wins" || math.Abs(lift-0.6) > 1e-9 {
		t.Fatalf("lift=%v p=%v verdict=%q", lift, p, verdict)
	}
	if _, _, v := ZTest(1000, 80, 1000, 50); v != "A wins" {
		t.Fatalf("verdict = %q", v)
	}
	if _, _, v := ZTest(50, 1, 50, 10); v != "not significant yet" {
		t.Fatalf("small sample verdict = %q", v)
	}
	if _, p, v := ZTest(500, 0, 500, 0); p != 1 || v != "not significant yet" {
		t.Fatalf("no clicks: p=%v v=%q", p, v)
	}
	if _, _, v := ZTest(1000, 50, 1000, 55); v != "not significant yet" {
		t.Fatalf("tiny lift verdict = %q", v)
	}
}
