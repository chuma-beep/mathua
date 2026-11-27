package dsa

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func recurrenceProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		switch rand.Intn(3) {
		case 0:
			n := pick(5, 20)
			c := pick(1, 5)
			d := pick(2, 7)
			answer := c + d*(n-1)
			return problem(
				fmt.Sprintf("A recursive algorithm satisfies T(1) = %d and T(n) = T(n-1) + %d. Give T(%d).", c, d, n),
				num(answer),
				fmt.Sprintf("Unroll the recurrence: T(n) = %d + %d(n-1). At n = %d this is %d + %d*%d = %d, which is Theta(n).", c, d, n, c, d, n-1, answer))
		case 1:
			n := pick(5, 20)
			answer := n * (n + 1) / 2
			return problem(
				fmt.Sprintf("A recursive algorithm satisfies T(1) = 1 and T(n) = T(n-1) + n. Give T(%d).", n),
				num(answer),
				fmt.Sprintf("Unrolling gives 1 + 2 + ... + %d = %d*%d/2 = %d, which is Theta(n^2).", n, n, n+1, answer))
		default:
			n := pick(5, 18)
			c := pick(2, 6)
			answer := c + (n*(n+1)/2 - 1)
			return problem(
				fmt.Sprintf("A recursive algorithm satisfies T(1) = %d and T(n) = T(n-1) + n. Give T(%d).", c, n),
				num(answer),
				fmt.Sprintf("The added terms are 2 + 3 + ... + %d = %d*%d/2 - 1 = %d, and adding the base %d gives %d. The class is Theta(n^2).", n, n, n+1, n*(n+1)/2-1, c, answer))
		}

	case 2:
		b := choose(2, 3)
		d := pick(2, 4)
		offset := choose(-1, 0, 1)
		a := 1
		for i := 0; i < d+offset; i++ {
			a *= b
		}
		if a < 2 {
			a = b
			offset = 0
		}
		p := d
		logPart := d + offset
		if logPart > p {
			p = logPart
		}
		return problem(
			fmt.Sprintf("For T(n) = %d T(n/%d) + n^%d, use the master theorem to give the exponent p of the dominant polynomial n^p (ignore any separate log factor).", a, b, d),
			num(p),
			fmt.Sprintf("Here log_%d(%d) = %d and d = %d. The larger of the two decides the class, so p = %d. When the two are equal the bound also has a log n factor, but the exponent is still %d.", b, a, logPart, d, p, p))

	default:
		switch rand.Intn(4) {
		case 0:
			k := pick(3, 6)
			n := 1 << k
			answer := n * (k + 1)
			return problem(
				fmt.Sprintf("For n = %d (a power of two), solve T(1) = 1 and T(n) = 2T(n/2) + n. Give T(n).", n),
				num(answer),
				fmt.Sprintf("Every one of the k+1 = %d levels costs n = %d, so the total is %d*%d = %d. The class is Theta(n log n).", k+1, n, n, k+1, answer))
		case 1:
			k := pick(2, 4)
			n := 1 << k
			answer := n * n * (k + 1)
			return problem(
				fmt.Sprintf("For n = %d (a power of two), solve T(1) = 1 and T(n) = 4T(n/2) + n^2. Give T(n).", n),
				num(answer),
				fmt.Sprintf("There are k+1 = %d levels and each costs n^2 = %d, so the total is %d. The work is balanced across all levels, which matches log_2(4) = 2 = d.", k+1, n*n, answer))
		case 2:
			a := pick(2, 4)
			b := choose(2, 3)
			k := pick(2, 4)
			n := 1
			for i := 0; i < k; i++ {
				n *= b
			}
			leaves := 1
			for i := 0; i < k; i++ {
				leaves *= a
			}
			return problem(
				fmt.Sprintf("A recursion tree for T(n) = %d T(n/%d) has %d levels of recursive calls above the leaves. How many leaves does the tree have when n = %d?", a, b, k, n),
				num(leaves),
				fmt.Sprintf("Each level multiplies the number of nodes by %d, so after %d levels there are %d^%d = %d leaves. The leaf count drives the class when it dominates the combine cost.", a, k, a, k, leaves))
		default:
			k := pick(3, 5)
			n := 1 << k
			answer := 2*n*n - n
			return problem(
				fmt.Sprintf("For n = %d (a power of two), solve T(1) = 1 and T(n) = 2T(n/2) + n^2. Give T(n).", n),
				num(answer),
				fmt.Sprintf("The level costs are n^2, n^2/2, n^2/4, ..., 1. Their sum is n^2(2 - 1/n) = %d. The top level dominates, so T(n) = Theta(n^2).", answer))
		}
	}
}
