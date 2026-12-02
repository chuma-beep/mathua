# Minkowski's inequality

Minkowski's inequality is the triangle inequality for Lp norms. It says the norm of a sum is at most the sum of the norms.

## The triangle inequality

For two vectors, the norm of their sum is at most the sum of their norms. On Euclidean space this is the ordinary triangle inequality. The inequality is what makes Lp a normed space.

## Norm of a sum

Add the vectors componentwise and then compute the norm. The result is bounded by the two separate norms. The finite examples check the bound directly.

## Equality case

Equality holds when the vectors are nonnegative scalar multiples of one another. The proportionality constant is the scalar. This is the equality condition in the triangle inequality.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Minkowski's inequality)

For $1 \le p < \infty$ and $f, g \in L^p$, $\|f + g\|_p \le \|f\|_p + \|g\|_p$.

## Proof

The case $p = 1$ is the triangle inequality for integrals. For $p > 1$ write $|f+g|^p \le |f||f+g|^{p-1} + |g||f+g|^{p-1}$ and integrate. Hölder's inequality with exponents $p$ and $p/(p-1)$ bounds the first term by $\|f\|_p \left(\int |f+g|^p\right)^{1 - 1/p}$, and the same for the second. Adding gives $\|f+g\|_p^p \le (\|f\|_p + \|g\|_p)\|f+g\|_p^{p-1}$, and dividing by the last factor when it is nonzero yields the inequality.

## Worked example

Verify Minkowski for $p = 2$ with $f = (1,1)$ and $g = (1,-2)$.

**Step 1.** $f + g = (2,-1)$, so $\|f+g\|_2 = \sqrt{5} \approx 2.236$.

**Step 2.** $\|f\|_2 = \sqrt2 \approx 1.414$ and $\|g\|_2 = \sqrt5 \approx 2.236$.

**Step 3.** $2.236 \le 1.414 + 2.236 = 3.650$.

**Answer.** The inequality holds with a wide margin.

**Check.** Equality occurs only when $g$ is a nonnegative multiple of $f$; here $g = (1,-2)$ is not a multiple of $(1,1)$, which explains the gap.

### Counterexample

The hypothesis $p \ge 1$ is essential. For $p = 1/2$ and the same vectors, $\|f\|_{1/2} = (1 + 1)^2 = 4$ and $\|g\|_{1/2} = (1 + 2)^2 = 9$, while $\|f+g\|_{1/2} = (2 + 1)^2 = 9$. Then $9 \le 4 + 9$ holds here, but taking $f = (1,0)$, $g = (0,1)$ gives $\|f+g\|_{1/2} = 4$ against $\|f\|_{1/2} + \|g\|_{1/2} = 2$, so the inequality fails, and for $p < 1$ the functional is not a norm at all.
