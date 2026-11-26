package discrete

import (
	"regexp"
	"strconv"
	"testing"
)

// The dynamic-programming practice used to offer only cases where greedy tied
// the optimum, so the contrast the lesson draws never appeared. The second item
// now draws from two fixed instances where greedy is strictly worse.
func TestDPSeparatesGreedyFromOptimal(t *testing.T) {
	shape := regexp.MustCompile(`denominations ([\d,]+), what is the minimum number of coins needed to make (\d+)\?`)
	for i := 0; i < 200; i++ {
		p := w6DP(2)
		m := shape.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp2 question not in the expected form: %q", p.Question)
		}
		coins := w6DParseInts(m[1])
		total, _ := strconv.Atoi(m[2])
		optimal := w6MinCoins(coins, total)
		if p.Answer != strconv.Itoa(optimal) {
			t.Fatalf("optimum for %d is %d, got answer %s", total, optimal, p.Answer)
		}
		remaining, greedy := total, 0
		for remaining > 0 {
			for j := len(coins) - 1; j >= 0; j-- {
				if coins[j] <= remaining {
					remaining -= coins[j]
					greedy++
					break
				}
			}
		}
		if greedy <= optimal {
			t.Fatalf("target %d no longer separates greedy (%d) from optimal (%d)", total, greedy, optimal)
		}
	}
}
