# The Radon-Nikodym theorem

The Radon-Nikodym theorem gives a density for one measure with respect to another. It is the measure-theoretic form of a derivative.

## Absolute continuity

A measure \(\nu\) is absolutely continuous with respect to \(\mu\) when \(\mu(A) = 0\) implies \(\nu(A) = 0\), written \(\nu \ll \mu\). If \(\nu\) is given by a density \(f\), then \(\nu(A) = \int_A f \, d\mu\), and the implication is immediate.

## The density

Under absolute continuity and sigma-finiteness, a density exists. Take \(\nu([a,b]) = \int_a^b 3t^2\,dt\) on \([0,1]\). The density is \(f(t) = 3t^2\), and \(\nu([0,1]) = 1\). The density is unique up to agreement almost everywhere, so \(f\) and \(f + 1_{\{0\}}\) give the same measure.

## Conditional expectation

Conditional expectation is a Radon-Nikodym derivative. For a uniform variable on \([0,1]\) and the partition into \([0,1/2)\) and \([1/2,1]\), the conditional expectation is \(1/4\) on the first atom and \(3/4\) on the second. Each value is the average of the variable over its atom.

The theorem names the density that absolute continuity promises, and conditional expectation is its most used instance.

## Theorem (Radon–Nikodym)

Let $\mu, \nu$ be sigma-finite measures on a measurable space with $\nu \ll \mu$, that is $\mu(E) = 0$ implies $\nu(E) = 0$. Then there is a measurable $f \ge 0$, unique up to $\mu$-null sets, with $\nu(E) = \int_E f\,d\mu$ for every measurable $E$.

## Proof

Assume both finite first. Consider the finite measure $\rho = \mu + \nu$ and the functional $\varphi(g) = \int g\,d\nu$ on $L^2(\rho)$; by Cauchy–Schwarz it is bounded, so Riesz representation gives $h \in L^2(\rho)$ with $\int g\,d\nu = \int gh\,d\rho$. Rearranging, $\int g(1 - h)\,d\nu = \int gh\,d\mu$, and one shows $0 \le h \le 1$ $\rho$-almost everywhere and $h < 1$ $\nu$-almost everywhere. Then $f = h/(1-h)$ satisfies $\nu(E) = \int_E f\,d\mu$. Uniqueness follows because two such densities have equal integrals over every $E$. The sigma-finite case follows by exhausting the space and summing.

## Worked example

Find the density of $\nu(E) = \int_E 3x^2\,dx$ with respect to Lebesgue measure.

**Step 1.** $\nu$ is absolutely continuous with $m$ because a null set contributes integral zero.

**Step 2.** The relation $\nu(E) = \int_E 3x^2 dx$ exhibits the density directly.

**Step 3.** The function $f(x) = 3x^2$ is measurable and nonnegative.

**Answer.** $d\nu/dm = 3x^2$, and $\nu([0,1]) = 1$.

**Check.** $\int_0^1 3x^2 dx = 1$, matching $\nu([0,1])$ by the definition.

### Counterexample

Absolute continuity cannot be dropped. Let $\nu = \delta_0$, the point mass at the origin, and $\mu$ Lebesgue measure. Then $\mu(\{0\}) = 0$ while $\nu(\{0\}) = 1$, so $\nu$ is not absolutely continuous and no density exists: a density $f$ would give $\int_{\{0\}}f = 0$, never $1$. The Lebesgue decomposition separates such a measure into an absolutely continuous part and a singular part.
