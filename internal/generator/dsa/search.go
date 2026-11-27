package dsa

import (
	"fmt"
	"math/rand"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

func binarySearchProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			k := pick(3, 7)
			n := 1<<k - 1
			return problem(
				fmt.Sprintf("Binary search runs on a sorted array of n = %d elements. What is the maximum number of comparisons it needs?", n),
				num(k),
				fmt.Sprintf("Since n = 2^%d - 1, each comparison halves the remaining interval and the maximum is k = %d comparisons. In general the bound is floor(log2 n) + 1.", k, k))
		}
		n := pick(5, 100)
		return problem(
			fmt.Sprintf("Binary search runs on a sorted array of n = %d elements. What is the maximum number of comparisons it needs?", n),
			num(floorLog2(n)+1),
			fmt.Sprintf("Each comparison discards half of the candidates, so the maximum is floor(log2 %d) + 1 = %d. This is the worst-case count, not an average over successful searches.", n, floorLog2(n)+1))

	case 2:
		n := pick(16, 80)
		k := pick(1, 4)
		answer := ceilDiv(n, 1<<k)
		return problem(
			fmt.Sprintf("A binary-search loop has n = %d candidate positions. After %d halvings, what is the largest possible number of candidates still inside the bound invariant?", n, k),
			num(answer),
			fmt.Sprintf("The interval length is divided by 2 each step, so it is at most ceil(%d/2^%d) = ceil(%d/%d) = %d. The invariant says the target, if present, remains inside those candidates.", n, k, n, 1<<k, answer))

	default:
		n := pick(8, 12)
		arr := make([]int, n)
		for i := range arr {
			arr[i] = pick(1, 5)
		}
		sort.Ints(arr)
		target := arr[pick(0, n-1)]
		first, last, insertion := -1, -1, 0
		for i, v := range arr {
			if v == target {
				if first < 0 {
					first = i
				}
				last = i
			}
			if v < target {
				insertion = i + 1
			}
		}
		switch rand.Intn(3) {
		case 0:
			return problem(
				fmt.Sprintf("A sorted array is A = [%s]. A binary search adapted to find the first occurrence of %d records each match and keeps searching left. Give the 1-based index of the first occurrence.", nums(arr), target),
				num(first+1),
				fmt.Sprintf("Stopping at the first match is not enough because duplicates can lie to its left. The invariant becomes \"the first occurrence is in [lo, hi]\", and the recorded match narrows the left side until the boundary is found at index %d.", first+1))
		case 1:
			return problem(
				fmt.Sprintf("A sorted array is A = [%s]. A binary search adapted to find the last occurrence of %d records each match and keeps searching right. Give the 1-based index of the last occurrence.", nums(arr), target),
				num(last+1),
				fmt.Sprintf("The last occurrence is the right boundary of the block of %d values. Continuing right after a match preserves the invariant that the last occurrence remains in the interval, and the final recorded match is at index %d.", target, last+1))
		default:
			return problem(
				fmt.Sprintf("A sorted array is A = [%s]. A binary search finds the insertion point of %d, the first index whose value is at least %d. Give that 1-based position, or %d if every value is smaller.", nums(arr), target, target, n+1),
				num(insertion+1),
				fmt.Sprintf("The insertion point is the first position whose value is at least %d. Here that is index %d, found by the same halving invariant with the equality case resolved to the left.", target, insertion+1))
		}
	}
}

func hashingProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		alphas := []struct {
			alpha float64
			n     int
			m     int
		}{
			{0.5, 10, 20},
			{0.6, 12, 20},
			{0.75, 15, 20},
			{0.8, 16, 20},
		}
		c := alphas[rand.Intn(len(alphas))]
		switch rand.Intn(3) {
		case 0:
			answer := (1 + 1/((1-c.alpha)*(1-c.alpha))) / 2
			return problem(
				fmt.Sprintf("An open-addressing hash table with linear probing holds n = %d keys in m = %d buckets. Give the standard linear-probing approximation for the expected number of probes in an unsuccessful search, rounded to two decimals.", c.n, c.m),
				fmt.Sprintf("%.2f", answer),
				fmt.Sprintf("The load factor is alpha = %d/%d = %.2f. Linear probing needs about (1/2)(1 + 1/(1-alpha)^2) probes when the key is absent, which is %.2f here. The uniform-hashing formula 1/(1-alpha) is a different model.", c.n, c.m, c.alpha, answer))
		case 1:
			answer := (1 + 1/(1-c.alpha)) / 2
			return problem(
				fmt.Sprintf("An open-addressing hash table with linear probing holds n = %d keys in m = %d buckets. Give the standard linear-probing approximation for the expected number of probes in a successful search, rounded to two decimals.", c.n, c.m),
				fmt.Sprintf("%.2f", answer),
				fmt.Sprintf("The load factor is alpha = %.2f. A successful search averages about (1/2)(1 + 1/(1-alpha)) probes, which is %.2f here. This is an expected cost under the linear-probing model.", c.alpha, answer))
		default:
			answer := c.alpha
			return problem(
				fmt.Sprintf("A separate-chaining hash table holds n = %d keys in m = %d buckets. Under uniform hashing, give the expected number of key comparisons in an unsuccessful search, rounded to two decimals.", c.n, c.m),
				fmt.Sprintf("%.2f", answer),
				fmt.Sprintf("The expected chain length is alpha = %.2f. An unsuccessful search walks the whole chain, so it makes alpha = %.2f key comparisons; the bucket head is pointer traversal, not a key comparison.", c.alpha, answer))
		}

	case 2:
		n := pick(8, 15)
		m := pick(5, 9)
		perm := rand.Perm(40)
		keys := make([]int, n)
		for i := range keys {
			keys[i] = perm[i] + 1
		}
		buckets := make([]int, m)
		for _, k := range keys {
			buckets[k%m]++
		}
		nonempty := 0
		collisions := 0
		for _, size := range buckets {
			if size > 0 {
				nonempty++
			}
			collisions += size * (size - 1) / 2
		}
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("The keys [%s] are inserted into a table with m = %d buckets using h(k) = k mod %d. How many colliding pairs are there, counting two keys as a colliding pair when they share a bucket?", nums(keys), m, m),
				num(collisions),
				fmt.Sprintf("The bucket counts are %s. A bucket of size s contributes s(s-1)/2 colliding pairs, and summing over the buckets gives %d collisions. This is the cost chaining must absorb.", fmtBucketCounts(buckets), collisions))
		}
		return problem(
			fmt.Sprintf("The keys [%s] are inserted into a table with m = %d buckets using h(k) = k mod %d. How many buckets remain empty?", nums(keys), m, m),
			num(m-nonempty),
			fmt.Sprintf("The bucket counts are %s, so %d of the %d buckets are occupied and %d are empty. A uniform-looking spread is an assumption about the hash, not a guarantee for every key set.", fmtBucketCounts(buckets), nonempty, m, m-nonempty))

	default:
		switch rand.Intn(3) {
		case 0:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("A hash table starts at capacity 1 and doubles when full. Over n = %d insertions, how many keys are reinserted in total?", n),
				num(n-1),
				fmt.Sprintf("Resizing copies 1, 2, 4, ..., %d keys, which sums to %d = n - 1. The total is linear, so the amortized cost per insertion is constant even though one resize is linear.", n/2, n-1))
		case 1:
			k := pick(3, 7)
			return problem(
				fmt.Sprintf("A hash table starts at capacity 1 and doubles when full. Before it first holds 2^%d keys, how many resizes does it perform?", k),
				num(k),
				fmt.Sprintf("The capacity passes through 1, 2, 4, ..., 2^%d, so there are %d doublings. Each resize is Theta(n) but the geometric total is Theta(n).", k, k))
		default:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("A hash table at capacity n = %d is full. The next insertion doubles the capacity and rehashes every stored key. How many keys are rehashed by that one insertion?", n),
				num(n),
				fmt.Sprintf("All %d stored keys move to the new table. This is the worst-case cost of one insertion; the amortized cost over a doubling sequence is constant.", n))
		}
	}
}

func fmtBucketCounts(buckets []int) string {
	return fmt.Sprintf("[%s]", nums(buckets))
}
