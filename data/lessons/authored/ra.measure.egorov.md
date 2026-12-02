# Egorov's theorem

Egorov's theorem turns almost everywhere convergence into uniform convergence after a small set is discarded. It requires a finite measure space.

## Almost uniform convergence

On a finite measure space, if \(f_n \to f\) almost everywhere then for every \(\varepsilon > 0\) there is a measurable set \(A\) with \(\mu(A) < \varepsilon\) such that \(f_n \to f\) uniformly on the complement. The convergence is called almost uniform.

## The exceptional set

The set \(A\) collects the points where convergence is slow. On \([0,1]\) the functions \(t^n\) converge to 0 pointwise but not uniformly. Take \(A = (0.99, 1]\), of measure 0.01. On the complement the supremum of \(t^n\) is \(0.99^n\), which falls below 0.01 once \(n > 458\).

## Finite measure

Finiteness is essential. On the line the functions \(1_{[n, n+1]}\) converge to 0 pointwise, yet any set on which the convergence is uniform must miss almost all of each far interval. Its complement then has infinite measure, and no small exceptional set exists.

Egorov's theorem says pointwise convergence is uniform once a small set is removed, and finite measure is the price of that removal.

## Theorem (Egorov's theorem)

Let $m(X) < \infty$ and $f_n \to f$ almost everywhere with all functions measurable. For every $\varepsilon > 0$ there is a measurable $E$ with $m(X \setminus E) < \varepsilon$ on which $f_n \to f$ uniformly.

## Proof

For $k, j \ge 1$ let $E_{k,j} = \bigcup_{n \ge j}\{|f_n - f| > 1/k\}$. For fixed $k$ these decrease to a null set as $j$ grows, so by continuity of measure from above $m(E_{k,j}) \to 0$. Choose $j_k$ with $m(E_{k,j_k}) < \varepsilon/2^k$ and put $E = X \setminus \bigcup_k E_{k,j_k}$. Then $m(X \setminus E) < \varepsilon$, and on $E$ the inequality $|f_n - f| \le 1/k$ holds for all $n \ge j_k$, which is uniform convergence.

## Worked example

Apply Egorov to $f_n = x^n$ on $[0,1]$.

**Step 1.** The limit is $0$ on $[0,1)$ and $1$ at $1$, so convergence holds almost everywhere.

**Step 2.** Given $\varepsilon > 0$ remove the small interval $(1 - \delta, 1]$ with $\delta < \varepsilon$.

**Step 3.** On $[0, 1-\delta]$ the error is at most $(1-\delta)^n \to 0$ uniformly.

**Answer.** Uniform convergence holds off a set of measure $\delta$, as the theorem promises.

**Check.** With $\delta = 0.01$ the sup error at $n = 1000$ is $0.99^{1000} \approx 4\times10^{-5}$, which is uniform in $x$.

### Counterexample

Finiteness of the measure is essential. On $\mathbb{R}$ take $f_n = \mathbf{1}_{[n, n+1]}$, which converges to $0$ pointwise, but the set where $f_n \ne 0$ has measure $1$ for every $n$, so no set of finite measure can remove all of them. The proof fails at the first step, where the decreasing sequence $E_{k,j}$ has infinite measure and continuity from above no longer applies.
