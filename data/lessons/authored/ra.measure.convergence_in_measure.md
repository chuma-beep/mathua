# Convergence in measure

Convergence in measure says the set where a sequence differs from its limit by more than a fixed amount shrinks to nothing. It is weaker than uniform convergence and it does not require a limit almost everywhere.

## The definition

A sequence converges in measure to \(f\) when \(\mu(\{|f_n - f| > \varepsilon\}) \to 0\) for every \(\varepsilon > 0\). On \([0,1]\) the functions \(t^n\) tend to 0 in measure, since the set where \(t^n > 0.01\) is \((0.01^{1/n}, 1]\) and its measure tends to 0.

## Almost everywhere versus in measure

Almost everywhere convergence implies convergence in measure on a finite measure space. The converse fails. The moving bump is an indicator of an interval of length \(2^{-k}\) that slides across \([0,1]\), and it converges to 0 in measure. Every point is covered infinitely often, so there is no pointwise convergence.

## Cauchy in measure

A sequence that is Cauchy in measure has a subsequence converging almost everywhere. The moving bump is Cauchy in measure, and a subsequence whose intervals shrink toward a fixed point converges there. Completeness of \(L^1\) is proved through this route.

Convergence in measure measures the size of the disagreement rather than its location, and that size is what the integral can control.

## Theorem (Convergence in measure implies an almost-everywhere subsequence)

Let $f_n \to f$ in measure on a measure space, meaning $m(\{|f_n - f| > \varepsilon\}) \to 0$ for every $\varepsilon > 0$. Then there is a subsequence $f_{n_k} \to f$ almost everywhere.

## Proof

Choose $n_k$ increasing with $m(\{|f_{n_k} - f| > 2^{-k}\}) < 2^{-k}$. Let $E_k = \{|f_{n_k} - f| > 2^{-k}\}$ and $E = \bigcap_{j}\bigcup_{k \ge j} E_k$. Then $m\left(\bigcup_{k\ge j}E_k\right) \le \sum_{k \ge j}2^{-k} \to 0$, so $m(E) = 0$. If $x \notin E$ then $x$ lies in only finitely many $E_k$, so $|f_{n_k}(x) - f(x)| \le 2^{-k}$ for all large $k$, and the subsequence converges at $x$.

## Worked example

Examine $f_n = \mathbf{1}_{[k/n, (k+1)/n)}$ on $[0,1]$ as $n$ runs and $k$ ranges over $0, \ldots, n-1$.

**Step 1.** For $\varepsilon < 1$ the set where $f_n \ne 0$ has measure $1/n$, so $f_n \to 0$ in measure.

**Step 2.** Every point of $[0,1]$ lies in infinitely many of the moving indicators, so the full sequence does not converge pointwise anywhere.

**Step 3.** The subsequence taking one indicator per scale, say the leftmost, converges to $0$ everywhere.

**Answer.** Convergence in measure holds, full pointwise convergence fails, and a subsequence recovers it.

**Check.** The diagonal choice $k = 0$ for each $n$ gives the intervals $[0, 1/n)$, whose indicators decrease to $0$ pointwise.

### Counterexample

Pointwise convergence does not give convergence in measure without a finiteness hypothesis, and the escaping bumps show it. On $\mathbb{R}$ let $f_n = \mathbf{1}_{[n, n+1]}$. Then $f_n \to 0$ pointwise but $m(\{|f_n| > 1/2\}) = 1$ for every $n$, so convergence in measure fails. The mass leaves every bounded region, which the definition cannot see.
