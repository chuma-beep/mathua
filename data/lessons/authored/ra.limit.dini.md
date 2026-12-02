# Dini's theorem

Dini's theorem upgrades pointwise convergence to uniform convergence under a monotonicity hypothesis. It is the standard route from a pointwise limit to a uniform one on a compact interval.

## Monotone convergence of functions

Let \(f_n\) be continuous on a compact set and increase pointwise to a continuous \(f\). Then \(f_n \to f\) uniformly. On \([0, 1/2]\) the functions \(t^n\) increase to 0, and the supremum of \(t^n\) is \((1/2)^n\), which tends to 0.

## Compactness

The proof covers the compact set by finitely many intervals on which \(f - f_n\) is already small at one point. Compactness turns the pointwise control into a finite cover. At each stage the increase of \(f_n\) carries the smallness from that point to a whole neighbourhood.

## Why monotonicity is needed

Without monotonicity the conclusion fails. The functions \(g_n(t) = \max(0, 1 - |nt - 1|)\) are continuous. Each rises to height 1 near \(t = 1/n\) and tends to 0 at every point of \([0,1]\). The convergence is not uniform, because the supremum stays at 1. The limit here is continuous, so compactness alone does not help.

Dini's theorem trades a monotone hypothesis for a uniform conclusion, and the moving bump shows the trade is necessary.

## Theorem (Dini's theorem)

Let $f_n : K \to \mathbb{R}$ be continuous on a compact $K$, with $f_n \to f$ pointwise and $f$ continuous. If the convergence is monotone, meaning $f_n(x)$ is nondecreasing in $n$ for each $x$, or nonincreasing, then the convergence is uniform.

## Proof

Assume nondecreasing. Let $g_n = f - f_n$, which is continuous, nonnegative and nonincreasing pointwise to $0$. Given $\varepsilon > 0$, the sets $U_n = \{x : g_n(x) < \varepsilon\}$ are open and increasing, and they cover $K$ because $g_n(x) \to 0$. Compactness gives a finite subcover $U_{n_1}, \ldots, U_{n_m}$, and since the family is increasing the largest index $N = \max n_i$ has $U_N = K$. Hence $0 \le g_n(x) < \varepsilon$ for all $x$ and all $n \ge N$.

## Worked example

Show $f_n(x) = 1 - (1 - x)^n$ increases uniformly to $1$ on $[0,1/2]$.

**Step 1.** For each $x$ the sequence increases to $1$.

**Step 2.** The error is $(1-x)^n \le (1/2)^n$ on $[0,1/2]$.

**Step 3.** The bound is independent of $x$ and tends to $0$.

**Answer.** The convergence is uniform with sup error $(1/2)^n \to 0$.

**Check.** At $x = 1/2$ the error is exactly $2^{-n}$, so the bound is attained and the estimate is sharp.

### Counterexample

Every hypothesis matters. On the non-compact $(0,1)$ the functions $f_n(x) = x^n$ decrease pointwise to $0$, yet $\sup_x f_n(x) = 1$ for every $n$, so the convergence is not uniform. Monotonicity alone is not enough without compactness, and compactness alone is not enough without monotonicity, as the moving-bump examples show.
