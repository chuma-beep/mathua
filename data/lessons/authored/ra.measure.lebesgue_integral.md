# The Lebesgue integral

The Lebesgue integral extends the simple-function integral to a much larger class of functions. It agrees with the Riemann integral when both exist.

## Step functions

A step function is constant on finitely many measurable sets. Its integral is the sum of each constant times the measure of its set. The definition is the same as for simple functions.

## Comparison with Riemann

For a step function, the Riemann and Lebesgue integrals agree. The Lebesgue theory also integrates functions that are not Riemann integrable. The comparison is a consistency check, not a new value.

## Counting measure

Under counting measure, the integral is a weighted sum. The weights play the role of lengths. This finite model makes the abstract definition concrete.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (The Lebesgue integral is well defined)

For a nonnegative measurable $f$, define $\int f = \sup\left\{\int s : 0 \le s \le f,\ s \text{ simple}\right\}$. This value does not depend on any approximating sequence, agrees with the Riemann integral when both exist, and is additive and monotone.

## Proof

The supremum definition makes independence of approximations immediate. For agreement, if $f$ is Riemann integrable then for $\varepsilon > 0$ there are step functions $s \le f \le t$ with $\int(t - s) < \varepsilon$, and step functions are simple, so the supremum lies between the lower and upper Riemann integrals, which coincide. Additivity requires a lemma: for nonnegative measurable $f, g$ there are increasing simple sequences $s_n \uparrow f$ and $t_n \uparrow g$, whence $s_n + t_n \uparrow f + g$ and the monotone convergence theorem gives the result.

## Worked example

Compute the Lebesgue integral of the Dirichlet function on $[0,1]$.

**Step 1.** $D = \mathbf{1}_{\mathbb{Q}}$ is bounded by $1$ and measurable.

**Step 2.** Any simple function below $D$ is supported on a null set, so its integral is $0$.

**Step 3.** The supremum is therefore $0$.

**Answer.** $\int_0^1 D = 0$, although $D$ is not Riemann integrable.

**Check.** The upper Riemann sums equal $1$ and the lower equal $0$, so Riemann integration fails while the Lebesgue integral sees the rationals as negligible.

### Counterexample

The integral is not defined by a limit of Riemann sums, and where Riemann theory fails this one succeeds. On the other hand, the Lebesgue integral does not integrate everything: a nonmeasurable function such as $\mathbf{1}_V$ for a Vitali set has no Lebesgue integral at all, because the upper and lower approximations range over simple functions and the supremum is not attained in a consistent way. Measurability is the hypothesis that makes the definition work.
