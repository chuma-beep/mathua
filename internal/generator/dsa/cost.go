package dsa

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func costProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		switch rand.Intn(5) {
		case 0:
			n := pick(6, 18)
			answer := n * (n - 1) / 2
			return problem(
				fmt.Sprintf("A double loop runs once for every pair 1 <= i < j <= n. For n = %d, how many iterations does it perform?", n),
				num(answer),
				fmt.Sprintf("The pairs are counted by C(%d,2) = %d*%d/2 = %d.", n, n, n-1, answer))
		case 1:
			n := pick(6, 18)
			answer := n * (n + 1) / 2
			return problem(
				fmt.Sprintf("A double loop runs once for every pair 1 <= i <= j <= n. For n = %d, how many iterations does it perform?", n),
				num(answer),
				fmt.Sprintf("Including i = j adds the %d diagonal pairs, so the count is %d*%d/2 = %d.", n, n, n+1, answer))
		case 2:
			n := pick(7, 40)
			return problem(
				fmt.Sprintf("A loop with counter i = 1, 2, 4, 8, ... runs while i <= n. For n = %d, how many iterations does it perform?", n),
				num(floorLog2(n)+1),
				fmt.Sprintf("The counter takes the values 1 through the largest power of two at most %d, which is %d, so there are %d iterations.", n, 1<<floorLog2(n), floorLog2(n)+1))
		case 3:
			n := pick(8, 30)
			return problem(
				fmt.Sprintf("A single loop over n items performs one comparison per item. For n = %d, how many comparisons does it perform?", n),
				num(n),
				fmt.Sprintf("One comparison for each of the %d items gives %d comparisons.", n, n))
		default:
			n := pick(6, 16)
			answer := n + n*(n-1)/2
			return problem(
				fmt.Sprintf("An algorithm first scans n items once, then runs a double loop over all pairs 1 <= i < j <= n. For n = %d, how many iterations does it perform in total?", n),
				num(answer),
				fmt.Sprintf("The scan costs %d and the pair loop costs %d*%d/2 = %d, so the total is %d.", n, n, n-1, n*(n-1)/2, answer))
		}

	case 2:
		if rand.Intn(2) == 0 {
			a := pick(2, 6)
			b := a + pick(1, 15)
			n0 := ceilDiv(b, a)
			return problem(
				fmt.Sprintf("For T(n) = %d n^3 + %d n^2, find the smallest integer N such that %d n^2 <= %d n^3 for every n >= N.", a, b, b, a),
				num(n0),
				fmt.Sprintf("Divide by n^2: the inequality is %d <= %d n, so n >= %d/%d. The smallest integer is %d. Once n is that large, the n^3 term dominates and T(n) is Theta(n^3).", b, a, b, a, n0))
		}
		a := pick(2, 7)
		n := pick(4, 12)
		b := pick(3, 9)
		answer := a*n*n + b*n
		return problem(
			fmt.Sprintf("A loop body costs %d operations and runs n times, while an outer loop over n values adds %d operations per value. For n = %d, how many operations does the algorithm perform?", a, b, n),
			num(answer),
			fmt.Sprintf("The dominant term is %d n^2 and the lower-order term is %d n. At n = %d the exact count is %d*%d + %d*%d = %d, which is Theta(n^2).", a, b, n, a, n*n, b, n, answer))

	default:
		switch rand.Intn(4) {
		case 0:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("A dynamic array starts empty and doubles its capacity whenever it is full. How many element copies occur over n = %d insertions?", n),
				num(n-1),
				fmt.Sprintf("Copies happen when the capacity grows from 1, 2, 4, ..., %d, and 1 + 2 + ... + %d = %d = n - 1. The worst-case single insertion is Theta(n) but the amortized cost is constant.", n/2, n/2, n-1))
		case 1:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("A dynamic array has capacity %d and is full. The next insertion doubles the capacity and copies every stored element. How many elements are copied by that one insertion?", n),
				num(n),
				fmt.Sprintf("The array holds %d elements and the resize copies all %d of them. This is the worst-case cost of one insertion, not the amortized cost.", n, n))
		case 2:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("Over n = %d insertions a doubling array performs n - 1 element copies in total. What is the amortized number of copies per insertion, rounded to the nearest integer?", n),
				num(1),
				fmt.Sprintf("The total is %d copies over %d insertions, so the amortized cost is just under 1 copy per insertion, which rounds to 1. This is an amortized claim over the sequence, not a bound on every insertion.", n-1, n))
		default:
			k := pick(3, 7)
			return problem(
				fmt.Sprintf("A dynamic array starts at capacity 1 and doubles when full. How many resizes occur before it first holds 2^%d elements?", k),
				num(k),
				fmt.Sprintf("The capacity passes through 1, 2, 4, ..., 2^%d, so there are %d doublings. The total copied work is geometric even though the last resize is large.", k, k))
		}
	}
}
