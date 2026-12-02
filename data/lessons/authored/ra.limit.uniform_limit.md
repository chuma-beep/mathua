# Uniform limits of continuous functions

A uniform limit of continuous functions is continuous. Pointwise limits need not be, so uniformity is exactly the strength this theorem needs.

## The uniform metric

The distance between bounded functions is \(d(f,g) = \sup_x |f(x) - g(x)|\). The sequence \(f_n(t) = \sqrt{t^2 + 1/n}\) converges to \(|t|\) with \(d(f_n, |\cdot|) \le 1/\sqrt{n}\), which is 0.1 at \(n = 100\). Convergence in this metric is uniform convergence.

## Continuity is preserved

If each \(f_n\) is continuous at \(x\) and \(f_n \to f\) uniformly, then \(f\) is continuous at \(x\). Take \(\varepsilon = 0.01\) and choose \(n\) with \(d(f_n,f) < 0.003\). Then choose \(\delta\) from the continuity of that \(f_n\). The three errors add to at most 0.01. The limit \(|t|\) is continuous even though each approximant is smooth at the origin.

## Interchanging limits

Uniform convergence lets two limits be exchanged: \(\lim_{t \to x} \lim_n f_n(t) = \lim_n \lim_{t \to x} f_n(t)\). Pointwise convergence does not. The functions \(t^n\) on \([0,1]\) converge pointwise to the function that is 0 below 1 and 1 at 1, and the two orders disagree at the endpoint.

Uniformity controls the function as a whole, and that control is what continuity of the limit requires.

## Theorem (A uniform limit of continuous functions is continuous)

If $f_n : X \to \mathbb{R}$ are continuous and $f_n \to f$ uniformly, then $f$ is continuous.

## Proof

Let $\varepsilon > 0$ and $a \in X$. Choose $N$ with $|f_N(x) - f(x)| < \varepsilon/3$ for all $x$. By continuity of $f_N$ at $a$ choose $\delta$ with $|f_N(x) - f_N(a)| < \varepsilon/3$ for $d(x,a) < \delta$. Then for such $x$, $|f(x) - f(a)| \le |f(x) - f_N(x)| + |f_N(x) - f_N(a)| + |f_N(a) - f(a)| < \varepsilon$.

## Worked example

Show $\sum_{n\ge1} \frac{\sin(nx)}{n^2}$ defines a continuous function.

**Step 1.** Each partial sum is continuous.

**Step 2.** The M-test gives $\left|\frac{\sin(nx)}{n^2}\right| \le 1/n^2$ with $\sum 1/n^2 < \infty$, so the series converges uniformly.

**Step 3.** A uniform limit of continuous functions is continuous.

**Answer.** The sum is continuous on $\mathbb{R}$.

**Check.** The tail after $100$ terms is below $1/100$ at every point, so the partial sums approximate the sum uniformly, which is exactly the hypothesis used.

### Counterexample

Pointwise limits need not be continuous, and the standard family shows it. Let $f_n(x) = x^n$ on $[0,1]$. Each $f_n$ is continuous, and the pointwise limit is $0$ on $[0,1)$ and $1$ at $x = 1$, which is discontinuous. The convergence is not uniform: near $x = 1$ the graph drops from $1$ to $0$ over a shrinking interval, so the sup distance from the limit stays at $1$.
