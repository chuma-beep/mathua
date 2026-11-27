// Package dsa generates the Data Structures and Algorithms I pilot.
//
// The concept ids live in data/concepts/data_structures_algorithms.json and
// the lessons in data/lessons/authored/dsa.*.md. Every generator is keyed by
// knowledge-point ordinal so the three sections of a lesson each get their own
// practice family, which is the contract internal/generator/all enforces for a
// concept that is not grandfathered in section_alignment_baseline.json.
package dsa

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Register adds every DSA I concept to reg.
func Register(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"dsa.foundations.cost":        "cost",
		"dsa.foundations.recurrences": "recurrences",
		"dsa.arrays.invariant":        "array_invariant",
		"dsa.sorting.lower_bound":     "lower_bound",
		"dsa.sorting.merge":           "merge_sort",
		"dsa.sorting.quick":           "quick_sort",
		"dsa.sorting.heap":            "heap",
		"dsa.search.binary":           "binary_search",
		"dsa.hashing":                 "hashing",
		"dsa.trees.bst":               "bst",
		"dsa.trees.balanced":          "balanced",
		"dsa.sets.unionfind":          "union_find",
		"dsa.graphs.traversal":        "traversal",
		"dsa.graphs.shortest":         "shortest_path",
		"dsa.graphs.mst":              "mst",
	} {
		reg.Register(id, &dsaGen{kind: kind})
	}
}

type dsaGen struct{ kind string }

func (g *dsaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1
	}
	switch g.kind {
	case "cost":
		return costProblem(kp)
	case "recurrences":
		return recurrenceProblem(kp)
	case "array_invariant":
		return arrayInvariantProblem(kp)
	case "lower_bound":
		return lowerBoundProblem(kp)
	case "merge_sort":
		return mergeSortProblem(kp)
	case "quick_sort":
		return quickSortProblem(kp)
	case "heap":
		return heapProblem(kp)
	case "binary_search":
		return binarySearchProblem(kp)
	case "hashing":
		return hashingProblem(kp)
	case "bst":
		return bstProblem(kp)
	case "balanced":
		return balancedProblem(kp)
	case "union_find":
		return unionFindProblem(kp)
	case "traversal":
		return traversalProblem(kp)
	case "shortest_path":
		return shortestPathProblem(kp)
	case "mst":
		return mstProblem(kp)
	default:
		return generator.Problem{Question: "Unknown DSA generator", Answer: "0", Explanation: "No family was selected."}
	}
}

func pick(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func choose(values ...int) int { return values[rand.Intn(len(values))] }

func nums(values []int) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ",")
}

func num(v int) string { return strconv.Itoa(v) }

func ceilDiv(a, b int) int { return (a + b - 1) / b }

func floorLog2(n int) int {
	k := 0
	for n > 1 {
		n /= 2
		k++
	}
	return k
}

func ceilLog2(n int) int {
	k := 0
	p := 1
	for p < n {
		p *= 2
		k++
	}
	return k
}

func factorial(n int) int {
	f := 1
	for i := 2; i <= n; i++ {
		f *= i
	}
	return f
}

func sumInts(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

func problem(question, answer, explanation string) generator.Problem {
	return generator.Problem{Question: question, Answer: answer, Explanation: explanation}
}

func tupleProblem(question, answer, explanation string) generator.Problem {
	return generator.Problem{Question: question, Answer: answer, Explanation: explanation, GradingType: "tuple"}
}

func orderingProblem(question, answer, explanation string) generator.Problem {
	return generator.Problem{Question: question, Answer: answer, Explanation: explanation, GradingType: "ordering"}
}

func numericProblem(question, answer, explanation string) generator.Problem {
	return generator.Problem{Question: question, Answer: answer, Explanation: explanation, GradingType: "numeric"}
}

func letters(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = string(rune('A' + i))
	}
	return out
}

func describeSequence(label string, values []int) string {
	return fmt.Sprintf("%s = [%s]", label, nums(values))
}
