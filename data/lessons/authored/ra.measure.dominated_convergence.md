# The dominated convergence theorem

The dominated convergence theorem lets a limit pass through an integral when a single integrable function dominates the sequence.

## Limit of integrals

If the functions converge pointwise and are dominated by an integrable function, the integrals converge to the integral of the limit. The dominating function prevents mass from escaping.

## The dominating function

A bound on the absolute values of the functions gives a bound on the absolute values of their integrals. The bound is the integral of the dominating function. This is the key estimate.

## Indicator sequence

Indicators of expanding intervals converge to the indicator of the union. The constant function 1 dominates them. The limit of the integrals is the measure of the union.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Dominated convergence theorem)

Let $f_n \to f$ pointwise almost everywhere with $|f_n| \le g$ for an integrable $g$. Then $\int f_n \to \int f$.

## Proof

Apply Fatou's lemma to $g + f_n \ge 0$: $\int g + \int f \le \liminf \int (g + f_n) = \int g + \liminf \int f_n$, so $\int f \le \liminf \int f_n$. Apply the same to $g - f_n \ge 0$: $\int g - \int f \le \int g - \limsup \int f_n$, so $\limsup \int f_n \le \int f$. Hence the limit exists and equals $\int f$.

## Worked example

Compute $\lim_n \int_0^1 \frac{n x}{1 + n^2 x^2}\,dx$.

**Step 1.** Pointwise, for $x > 0$ the integrand tends to $0$; at $x = 0$ it is $0$.

**Step 2.** A dominating function: $\frac{nx}{1+n^2x^2} \le \frac{1}{2}$ by AM-GM, and $\frac12$ is integrable on $[0,1]$.

**Step 3.** Dominated convergence gives the limit $0$.

**Answer.** The limit of the integrals is $0$.

**Check.** Directly, $\int_0^1 \frac{nx}{1+n^2x^2}dx = \frac{\ln(1+n^2)}{2n} \to 0$, matching the theorem.

### Counterexample

A dominating integrable function cannot be dropped. On $(0,1)$ let $f_n = n\mathbf{1}_{(0,1/n)}$, which converges pointwise to $0$ while every integral is $1$. The least dominating function is essentially $1/x$, which is not integrable, so the theorem does not apply and the conclusion is false.
