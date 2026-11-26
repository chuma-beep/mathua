# Absolute continuity

Absolute continuity is the hypothesis that makes the fundamental theorem of calculus true for every point, not only almost everywhere. It is a statement about how the total variation of a function on a finite family of disjoint intervals is controlled by the total length of those intervals, and that control is exactly what integration by parts and the change of variables formula need.

## Definition and first consequences

**Definition.** A function \(f : [a, b] \to \mathbb{R}\) is **absolutely continuous** when, for every \(\varepsilon > 0\), there is a \(\delta > 0\) such that for every finite family of pairwise disjoint subintervals \((a_k, b_k)\) of \([a, b]\) with
\[
\sum_{k=1}^{n} (b_k - a_k) < \delta,
\]
one has
\[
\sum_{k=1}^{n} |f(b_k) - f(a_k)| < \varepsilon.
\]

The definition is stated first, before any formula for \(f\), because the property is about \(f\) itself and not about a chosen antiderivative. The quantifier order matters: \(\delta\) is chosen from \(\varepsilon\) alone and must work for every family of intervals, with no reference to where the intervals sit.

Several familiar implications follow directly.

**Proposition.** Every absolutely continuous function is uniformly continuous.

*Proof.* Take a single interval \((a_1, b_1) = (x, y)\). Given \(\varepsilon > 0\), choose \(\delta\) from the definition. If \(|x - y| < \delta\), the one-term sum is \(|f(y) - f(x)| < \varepsilon\), which is precisely uniform continuity. \(\square\)

**Proposition.** Every continuously differentiable function is absolutely continuous.

*Proof.* Let \(f\) be \(C^1\) on \([a, b]\) and let
\[
M = \sup_{t \in [a, b]} |f'(t)|,
\]
which is finite because \(f'\) is continuous on a compact interval. Given \(\varepsilon > 0\), take \(\delta = \varepsilon/(M + 1)\). For any disjoint family with total length below \(\delta\), the mean value theorem gives, for each \(k\), a point \(c_k\) with
\[
|f(b_k) - f(a_k)| = |f'(c_k)| (b_k - a_k) \le M (b_k - a_k).
\]
Summing,
\[
\sum_k |f(b_k) - f(a_k)| \le M \sum_k (b_k - a_k) < M \delta < \varepsilon.
\]
Hence \(f\) is absolutely continuous. \(\square\)

**Example.** The function \(f(x) = x^2\) on \([0, 1]\) is absolutely continuous, with \(M = 2\) and \(\delta = \varepsilon/3\). The estimate is not sharp, and sharpness is not the point: absolute continuity asks only that some \(\delta\) exist.

**Counterexample.** The Cantor function is uniformly continuous and not absolutely continuous. It is continuous on \([0, 1]\), hence uniformly continuous there, and it is differentiable with derivative \(0\) at every point outside the Cantor set. The Cantor set has measure zero, so the derivative vanishes almost everywhere. If the function were absolutely continuous, the fundamental theorem below would give
\[
f(1) - f(0) = \int_0^1 f'(t)\, dt = 0,
\]
but \(f(1) - f(0) = 1\). The contradiction shows that uniform continuity and differentiability almost everywhere do not imply absolute continuity.

The Cantor function is the standard warning that "continuous and differentiable almost everywhere" is not enough: the missing hypothesis is the uniform control of variation over small total length.

## Differentiable functions and uniform continuity

The two propositions above place absolute continuity between continuous differentiability and uniform continuity:
\[
C^1 \;\Longrightarrow\; \text{absolutely continuous} \;\Longrightarrow\; \text{uniformly continuous}.
\]
Neither arrow reverses. The Cantor function shows the second fails to reverse. For the first, a function can be absolutely continuous without being differentiable everywhere: \(f(x) = |x|\) on \([-1, 1]\) is absolutely continuous, since it is Lipschitz with constant \(1\), and it is not differentiable at \(0\).

**Proposition.** Every Lipschitz function is absolutely continuous.

*Proof.* If \(|f(x) - f(y)| \le L|x - y|\) for all \(x, y\), then for any disjoint family,
\[
\sum_k |f(b_k) - f(a_k)| \le L \sum_k (b_k - a_k),
\]
so \(\delta = \varepsilon/L\) works when \(L > 0\), and any \(\delta\) works when \(L = 0\). \(\square\)

**Example.** The function \(f(x) = \sqrt{x}\) on \([0, 1]\) is absolutely continuous. It is not Lipschitz near \(0\), because \((\sqrt{x} - 0)/(x - 0) = 1/\sqrt{x}\) is unbounded, but it is the integral of the integrable function \(1/(2\sqrt{t})\):
\[
\sqrt{x} = \int_0^x \frac{1}{2\sqrt{t}}\, dt.
\]
This is the model case: absolute continuity is the class of functions that are integrals of integrable functions.

**Counterexample.** The function
\[
f(x) = \begin{cases} x \sin(1/x), & x \in (0, 1], \\ 0, & x = 0, \end{cases}
\]
is continuous on \([0, 1]\) but not absolutely continuous. Its total variation over \([0, 1]\) is infinite: on the intervals between consecutive points where \(\sin(1/x) = \pm 1\), the function changes by an amount comparable to \(1/k\), and the harmonic sum diverges. A function with infinite total variation cannot satisfy the definition, because absolute continuity forces bounded variation. The example is continuous and differentiable on \((0, 1)\); what it lacks is control of the oscillation near the endpoint.

## The fundamental theorem

**Theorem.** Let \(f : [a, b] \to \mathbb{R}\) be absolutely continuous. Then \(f\) is differentiable almost everywhere, its derivative \(f'\) is integrable, and for every \(x \in [a, b]\),
\[
f(x) = f(a) + \int_a^x f'(t)\, dt.
\]

The statement is stronger than the Riemann integral version: it names the exact class of functions for which the integral of the derivative recovers the function at every point, not merely almost everywhere.

*Proof.* The argument has three steps.

**Step 1: absolute continuity gives bounded variation.** Partition \([a, b]\) into finitely many intervals and apply the definition with \(\varepsilon = 1\). There is a \(\delta > 0\) such that any disjoint family of total length below \(\delta\) has total variation below \(1\). Cover \([a, b]\) by finitely many intervals of length below \(\delta\); on each, the variation is bounded by \(1\), so the total variation over \([a, b]\) is finite. A bounded-variation function is the difference of two monotone functions, and monotone functions are differentiable almost everywhere. Hence \(f'\) exists almost everywhere.

**Step 2: the derivative is integrable and the integral is well defined.** Since \(f\) has bounded variation, \(f'\) is bounded in absolute value by the total variation on a set of full measure and is measurable; the integral \(\int_a^x f'(t)\, dt\) therefore exists.

**Step 3: the difference is constant.** Define
\[
g(x) = f(x) - f(a) - \int_a^x f'(t)\, dt.
\]
The function \(g\) is absolutely continuous, as a difference of absolutely continuous functions, and \(g' = 0\) almost everywhere. It remains to show that an absolutely continuous function with zero derivative almost everywhere is constant.

Fix \(c < d\) in \([a, b]\) and \(\varepsilon > 0\). Choose \(\delta\) from the absolute continuity of \(g\). Let \(E\) be the set of points of \((c, d)\) where \(g'\) exists and equals \(0\); its complement has measure zero. For each \(x \in E\), differentiability gives an interval \((x, x + h)\) on which \(|g(x + h) - g(x)| < \varepsilon h\). A covering argument (Vitali's covering lemma, or a finite subcover of the intervals after shrinking) selects finitely many disjoint such intervals covering \(E\) up to a set of measure below \(\delta\), and the complement is covered by intervals of total length below \(\delta\). On the first family the total change is at most \(\varepsilon (d - c)\), and on the second it is at most \(\varepsilon\) by absolute continuity. Therefore
\[
|g(d) - g(c)| \le \varepsilon (d - c) + \varepsilon.
\]
Since \(\varepsilon > 0\) is arbitrary, \(g(d) = g(c)\). The interval was arbitrary, so \(g\) is constant, and \(g(a) = 0\) gives \(g \equiv 0\). Hence \(f(x) = f(a) + \int_a^x f'(t)\, dt\). \(\square\)

**Example.** For \(f(x) = x^2\) on \([0, 1]\), the theorem gives
\[
x^2 = 0 + \int_0^x 2t\, dt,
\]
which is the usual computation. For the Cantor function the hypothesis fails, and the conclusion fails with it: the derivative is zero almost everywhere but the function climbs from \(0\) to \(1\).

**Corollary.** If \(f\) is absolutely continuous on \([a, b]\) and \(f' = 0\) almost everywhere, then \(f\) is constant.

The corollary is the precise sense in which the Cantor function is not an integral: it has the derivative of a constant and the values of a nonconstant function, and absolute continuity is the hypothesis that rules out exactly that possibility.

**Proposition.** Absolute continuity is preserved by sums, products and composition with a Lipschitz function, and if \(f\) is absolutely continuous and \(f' \in L^1\), then the integration by parts formula holds with the boundary terms evaluated at every point of the interval.

These closure properties are why the class is the natural domain of the fundamental theorem: it is closed under the operations that appear in the applications, and it is strictly larger than \(C^1\).
