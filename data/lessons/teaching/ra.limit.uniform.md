# Uniform Continuity

**Uniform continuity:** a function is uniformly continuous on a set when one distance delta controls the output for every pair of points, so the same delta works everywhere on the set.

## The definition

Uniform continuity strengthens ordinary continuity by making the choice of delta independent of the point. For every positive epsilon there is a single positive delta such that any two points of the set within delta of each other have outputs within epsilon, wherever those points lie. Ordinary continuity allows delta to depend on the point as well as on epsilon, which is weaker. The distinction matters because uniform continuity is what lets a limiting argument pass from local control to a statement holding across the whole set.

## Continuous but not uniformly

Ordinary continuity does not imply uniform continuity. The function which sends x to one over x is continuous on the interval from nought to one but not uniformly so, because near nought the graph becomes so steep that the required delta shrinks to nothing as the point approaches nought. The squaring function is continuous on the whole line but not uniformly continuous there, because points far out need a much smaller delta than points near the origin for the same output tolerance.

## Heine-Cantor and its uses

Uniform continuity is recovered on compact sets. The Heine-Cantor theorem states that a function continuous on a closed bounded interval is uniformly continuous there, so the compactness of the domain repairs the failure of the examples. Uniform continuity is the hypothesis that lets sequences of functions of a variable interchange limits with continuity and integration. It is also what guarantees that a Cauchy sequence of inputs produces a Cauchy sequence of outputs.

## Theorem (Continuity on a compact set is uniform)

If $f : K \to Y$ is continuous and $K$ is compact, then $f$ is uniformly continuous.

## Proof

Suppose not. Then there is $\varepsilon > 0$ and sequences $x_n, y_n \in K$ with $d(x_n, y_n) < 1/n$ but $d(f(x_n), f(y_n)) \ge \varepsilon$. By compactness pass to a subsequence with $x_{n_k} \to x \in K$; then $y_{n_k} \to x$ as well, because $d(y_{n_k}, x) \le d(y_{n_k}, x_{n_k}) + d(x_{n_k}, x) \to 0$. Continuity at $x$ gives both $f(x_{n_k}) \to f(x)$ and $f(y_{n_k}) \to f(x)$, so their distance tends to $0$, contradicting the lower bound $\varepsilon$.

## Worked example

Show $f(x) = x^2$ is uniformly continuous on $[0,2]$ and find a modulus.

**Step 1.** For $x, y \in [0,2]$, $|x^2 - y^2| = |x-y||x+y| \le 4|x-y|$.

**Step 2.** Given $\varepsilon > 0$ take $\delta = \varepsilon/4$.

**Step 3.** Then $|x - y| < \delta$ implies $|f(x) - f(y)| < \varepsilon$, with $\delta$ independent of the point.

**Answer.** $f$ is uniformly continuous with $\delta = \varepsilon/4$ on $[0,2]$.

**Check.** The bound $|x+y| \le 4$ is attained at $x = y = 2$, so the constant cannot be lowered much, and compactness is what makes it work.

### Counterexample

The same function on $\mathbb{R}$ is not uniformly continuous. For $x_n = n$ and $y_n = n + 1/n$ the inputs differ by $1/n \to 0$ while $|x_n^2 - y_n^2| = 2 + 1/n^2 \ge 2$. Similarly $1/x$ on $(0,1)$ has $|f(1/n) - f(1/(n+1))| = 1$, so no single $\delta$ serves all points; both failures come from the domain not being compact.
