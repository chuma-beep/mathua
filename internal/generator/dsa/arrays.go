package dsa

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type invariantClaim struct {
	text string
	true bool
}

func arrayInvariantProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(6, 10)
		k := pick(1, n-2)
		pool := []invariantClaim{
			{fmt.Sprintf("The first %d entries are sorted.", k+1), true},
			{fmt.Sprintf("The first %d entries are a permutation of the original first %d entries.", k+1, k+1), true},
			{fmt.Sprintf("The entries after position %d are unchanged from the input.", k+1), true},
			{"The number of insertions still to perform is a non-negative integer that decreases.", true},
			{fmt.Sprintf("Every key in the first %d entries is at most every key in the remaining entries.", k+1), false},
			{"The whole array is sorted.", false},
			{fmt.Sprintf("The first %d entries are the %d largest keys of the array.", k+1, k+1), false},
			{"The entries after the sorted prefix are themselves sorted.", false},
		}
		order := rand.Perm(len(pool))
		chosen := make([]invariantClaim, 0, 4)
		truths := 0
		for _, idx := range order[:4] {
			chosen = append(chosen, pool[idx])
			if pool[idx].true {
				truths++
			}
		}
		lines := make([]string, 4)
		for i, c := range chosen {
			lines[i] = fmt.Sprintf("(%c) %s", rune('a'+i), c.text)
		}
		explain := make([]string, 4)
		for i, c := range chosen {
			verdict := "false"
			if c.true {
				verdict = "true"
			}
			explain[i] = fmt.Sprintf("(%c) is %s", rune('a'+i), verdict)
		}
		return problem(
			fmt.Sprintf("Insertion sort has completed %d iterations, so the prefix of length %d is sorted. How many of these statements are guaranteed?\n%s", k, k+1, joinLines(lines)),
			num(truths),
			fmt.Sprintf("Exactly %d are guaranteed: %s. The sorted prefix is a permutation of the same input elements and the suffix has not been touched, but the prefix is not a barrier against smaller keys in the suffix and the suffix is not sorted.", truths, joinStrings(explain, ", ")))

	case 2:
		n := pick(5, 8)
		arr := rand.Perm(n)
		for i := range arr {
			arr[i]++
		}
		k := pick(1, n-1)
		after := append([]int(nil), arr...)
		for i := 1; i <= k; i++ {
			key := after[i]
			j := i - 1
			for j >= 0 && after[j] > key {
				after[j+1] = after[j]
				j--
			}
			after[j+1] = key
		}
		return tupleProblem(
			fmt.Sprintf("Insertion sort starts with %s and performs %d outer iterations. Give the array after those iterations, as values in index order separated by commas.", describeSequence("A", arr), k),
			nums(after),
			fmt.Sprintf("After %d insertions the first %d entries are sorted and hold the original first %d entries. The remaining entries are unchanged, so the array is [%s].", k, k+1, k+1, nums(after)))

	default:
		switch rand.Intn(3) {
		case 0:
			length := pick(6, 25)
			answer := length / 2
			return problem(
				fmt.Sprintf("A loop starts with i = 1 and j = %d and runs while i < j, increasing i by 1 and decreasing j by 1 each iteration. How many iterations does it perform?", length),
				num(answer),
				fmt.Sprintf("The gap j-i starts at %d and falls by 2 each time. It reaches at most 0 after ceil(%d/2) = %d iterations, so the variant bounds the loop.", length-1, length-1, answer))
		case 1:
			n := pick(9, 60)
			answer := floorLog2(n)
			return problem(
				fmt.Sprintf("A loop runs while n > 1 and replaces n by floor(n/2). Starting from n = %d, how many iterations does it perform?", n),
				num(answer),
				fmt.Sprintf("The value is halved each time, so it reaches 1 after floor(log2 %d) = %d iterations. The value n is a non-negative integer variant that decreases on every pass.", n, answer))
		default:
			length := pick(7, 28)
			answer := ceilDiv(length-1, 3)
			return problem(
				fmt.Sprintf("A loop starts with a gap of %d and decreases the gap by 3 each iteration, stopping when the gap is at most 0. How many iterations does it perform?", length-1),
				num(answer),
				fmt.Sprintf("The gap falls by 3 per iteration, so the iteration count is ceil(%d/3) = %d. A variant must be non-negative and strictly decrease, and this one does until the loop exits.", length-1, answer))
		}
	}
}

func joinLines(lines []string) string {
	var out strings.Builder
	for i, line := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(line)
	}
	return out.String()
}

func joinStrings(values []string, sep string) string {
	var out strings.Builder
	for i, v := range values {
		if i > 0 {
			out.WriteString(sep)
		}
		out.WriteString(v)
	}
	return out.String()
}
