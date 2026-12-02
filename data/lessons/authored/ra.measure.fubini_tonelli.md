# The Fubini-Tonelli theorem

The Fubini-Tonelli theorem turns a double integral into an iterated integral. Tonelli's version applies to nonnegative functions, and Fubini's version adds integrability.

## Iterated integrals

For a constant function on a rectangle, the double integral is the value times the area. Integrating in either order gives the same number. The two orders are two ways to sum the same mass.

## Swapping the order

When the hypotheses hold, the order of integration can be exchanged. The value is unchanged. The theorem is the justification for changing the order in a computation.

## Finite grid check

On a finite grid, a double sum is a finite iterated sum. The two orders always agree. This is the discrete model of Fubini's theorem.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Tonelli and Fubini)

Let $f$ be measurable on the product of two sigma-finite measure spaces. If $f \ge 0$, then $\int f\,d(m \times n) = \int\left(\int f(x,y)\,dn(y)\right)dm(x) = \int\left(\int f(x,y)\,dm(x)\right)dn(y)$, allowing $+\infty$. If $f$ is integrable, the same holds with finite values.

## Proof

For $f = \mathbf{1}_{A}$ with $A$ a measurable rectangle the identity is the definition of the product measure. Linearity extends it to simple functions, and monotone convergence to all nonnegative measurable $f$, which is Tonelli. For integrable $f$ apply Tonelli to $f^+$ and $f^-$ separately and subtract; integrability ensures the difference is well defined and the inner integrals are finite almost everywhere.

## Worked example

Evaluate $\int_0^1\int_0^1 (x + y)\,dx\,dy$ both ways.

**Step 1.** Inner in $x$: $\int_0^1 (x+y)dx = 1/2 + y$, then $\int_0^1 (1/2 + y)dy = 1$.

**Step 2.** Inner in $y$: $\int_0^1 (x+y)dy = x + 1/2$, then $\int_0^1(x + 1/2)dx = 1$.

**Answer.** Both iterated integrals equal $1$.

**Check.** The integrand is nonnegative and continuous, so Tonelli applies without any integrability worry, and the geometric average value $1$ over the unit square is consistent.

### Counterexample

Integrability is required for Fubini, and the classic failure is $\int_0^1\int_0^1 \frac{x^2 - y^2}{(x^2+y^2)^2}\,dy\,dx$. The inner integral in $y$ is $-\frac{x^2}{x^2+y^2}$ evaluated, giving $-\frac{1}{1+x^2}$ after substitution, and integrating in $x$ gives $-\pi/4$; reversing the order gives $+\pi/4$. The function is not absolutely integrable near the origin, so neither theorem applies and the two orders disagree.
