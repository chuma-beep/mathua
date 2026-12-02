# Uniform continuity

> Content sourced from [Algebrica](https://algebrica.org/uniform-continuity/), CC BY-NC 4.0. The compactness proof and the square-root example are additions.

Pointwise continuity chooses a tolerance for each point. Uniform continuity chooses one tolerance for the whole domain, which is what makes limits, extensions and numerical approximations behave the same everywhere.

## Uniform continuity and the failure of pointwise continuity

A function \(f: X \to Y\) between metric spaces is uniformly continuous when

\[
\forall \varepsilon > 0 \; \exists \delta > 0 \; \forall x,y \in X: \quad d_X(x,y) < \delta \implies d_Y(f(x),f(y)) < \varepsilon.
\]

The order of the quantifiers is the definition. Pointwise continuity allows \(\delta\) to depend on \(x\), and uniform continuity does not.

**Example (failure on an open interval).** On \((0,1)\), the function \(f(x) = 1/x\) is continuous. It is not uniformly continuous: with \(x_n = 1/n\) and \(y_n = 1/(n+1)\), the distance \(|x_n - y_n|\) tends to zero while \(|f(x_n) - f(y_n)| = 1\) for every \(n\).

**Example (failure on all of R).** The function \(f(x) = x^2\) is continuous on \(\mathbb{R}\) but not uniformly continuous. With \(x_n = n + 1/n\) and \(y_n = n\), the gap is \(1/n\), which tends to zero, while

\[
f(x_n) - f(y_n) = \left(n + \frac1n\right)^2 - n^2 = 2 + \frac{1}{n^2},
\]

which does not tend to zero. These sequences are unbounded, so they show a failure on \(\mathbb{R}\), not a failure on a closed interval.

Continuity alone does not let a function on a dense subset extend to the closure. If \(Y\) is complete and \(f\) is uniformly continuous on a dense subset \(D\) of \(X\), a continuous extension to \(X\) exists and is unique because Cauchy sequences in \(D\) have Cauchy images. In particular this holds for real-valued functions. Without uniform continuity the extension can fail: \(f(x) = 1/x\) on \((0,1)\) has no continuous extension to \([0,1]\).

## The definition and Lipschitz maps

A map is Lipschitz with constant \(L\) when \(d_Y(f(x),f(y)) \le L\,d_X(x,y)\) for all \(x,y\). Every Lipschitz map is uniformly continuous: take \(\delta = \varepsilon/L\) for \(L > 0\), and any \(\delta\) for \(L = 0\).

**Example.** The sine function is Lipschitz with constant \(1\), because \(|\sin x - \sin y| \le |x - y|\). It is uniformly continuous on \(\mathbb{R}\) with \(\delta = \varepsilon\).

**Example (uniform continuity without Lipschitz).** On \([0,1]\), \(f(x) = \sqrt{x}\) is uniformly continuous. For \(x,y \ge 0\),

\[
|\sqrt{x} - \sqrt{y}| \le \sqrt{|x-y|},
\]

so \(\delta = \varepsilon^2\) works. It is not Lipschitz: at \(y = 0\), the ratio \(|\sqrt{x} - 0|/|x - 0| = 1/\sqrt{x}\) is unbounded as \(x \to 0\). The derivative blows up at the endpoint, which rules out a Lipschitz bound but not uniform continuity.

## Heine–Cantor and its proof

**Theorem (Heine–Cantor).** If \(X\) is compact and \(f: X \to Y\) is continuous, then \(f\) is uniformly continuous.

*Proof.* Suppose not. Then there is \(\varepsilon > 0\) such that for every \(n\) there are \(x_n, y_n \in X\) with \(d_X(x_n,y_n) < 1/n\) and \(d_Y(f(x_n),f(y_n)) \ge \varepsilon\). Compactness of \(X\) gives a subsequence \(x_{n_k} \to x\). Since \(d_X(x_{n_k}, y_{n_k}) < 1/n_k\), the same subsequence has \(y_{n_k} \to x\). Continuity at \(x\) gives \(f(x_{n_k}) \to f(x)\) and \(f(y_{n_k}) \to f(x)\), so for large \(k\) the distance \(d_Y(f(x_{n_k}),f(y_{n_k}))\) is less than \(\varepsilon\), contradicting the choice of the pairs. Hence a single \(\delta\) works for the whole domain. \(\square\)

**Corollary.** Every continuous function on a closed bounded interval \([a,b]\) is uniformly continuous.

**Example.** On \([0,1]\), \(x^2\) is uniformly continuous by the theorem, and directly: \(|x^2 - y^2| = |x+y||x-y| \le 2|x-y|\), so \(\delta = \varepsilon/2\) works because both points lie in \([0,1]\).

The compactness hypothesis cannot be dropped. On \((0,1)\) the function \(1/x\) is continuous but not uniformly continuous, and the interval is not compact. On \(\mathbb{R}\) the function \(x^2\) is continuous but not uniformly continuous, and \(\mathbb{R}\) is not compact.

Two consequences used later: a uniformly continuous function sends Cauchy sequences to Cauchy sequences, and a continuous function on a compact set attains its extrema.

### Counterexample

Continuity on a non-compact domain does not upgrade to uniform continuity. On $(0,1)$ the function $f(x) = 1/x$ is continuous, yet for $\varepsilon = 1$ no $\delta$ works: take $x = 1/n$ and $y = 1/(n+1)$, whose distance is $\frac{1}{n(n+1)} \to 0$ while $|f(x) - f(y)| = 1$. The same phenomenon appears on $\mathbb{R}$ with $f(x) = x^2$, where $x = n$ and $y = n + 1/n$ differ by $1/n$ and the values differ by $2 + 1/n^2$. In both cases the derivative is unbounded, and Heine–Cantor's theorem does not apply because the domain is not compact.
