# Probability from a density curve

## Density curves



A density curve is nonnegative and encloses total area one.

Probability corresponds to area under the curve.

The total area condition fixes the normalising constant.

The total area condition is what makes a density a probability model. Multiplying an arbitrary positive curve by the right constant produces a valid density.

## Probability as area



An interval probability is a definite integral over that interval.

Tail probabilities are improper integrals.

Symmetry can replace a difficult tail calculation.

Areas translate directly into probabilities, so integration replaces counting outcomes. Tails are handled with limits and therefore become improper integrals.

## The normal density



The normal density is a bell-shaped curve centred at its mean.

The area within one standard deviation is about 68 percent.

Standardising converts any normal area to the standard normal.

The normal density has no elementary antiderivative, so tables or standardised values are used. The empirical rule gives quick estimates without a table.

## Worked example

Let $X$ have density $f(x)=2e^{-2x}$ for $x\ge 0$ and $f(x)=0$ otherwise. Find the normalising check and $P(X>1)$.

The total area is

$$\int_0^\infty 2e^{-2x}\,dx=\left[-e^{-2x}\right]_0^\infty=1.$$

The tail probability is

$$P(X>1)=\int_1^\infty 2e^{-2x}\,dx=e^{-2}\approx 0.1353.$$

Equivalently, the distribution function is $F(x)=1-e^{-2x}$ for $x\ge 0$, and $P(X>1)=1-F(1)=e^{-2}$.

## Derivation

A density is a nonnegative integrable function with total integral one. For an interval $(a,b]$,

$$P(a<X\le b)=\int_a^b f(x)\,dx,$$

because probabilities are assigned to intervals and must be additive over disjoint intervals; the integral is the unique additive assignment with density $f$. The distribution function is $F(x)=\int_{-\infty}^x f(t)\,dt$, and the fundamental theorem of calculus gives $F'(x)=f(x)$ at every point where $f$ is continuous. Tail probabilities are limits of proper integrals, so they are improper integrals. For the normal density, the normalising constant follows from $\int_{-\infty}^\infty e^{-x^2/2}dx=\sqrt{2\pi}$, which is evaluated by squaring the integral and using polar coordinates.
