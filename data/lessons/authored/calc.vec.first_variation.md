# The first variation

The first variation measures how a functional changes under a small perturbation of its argument. Setting it to zero gives the stationary condition.

## Variation of a functional

Perturb the curve by a small function delta y. The linear term in the expansion is the first variation. It contains an interior term and a boundary term after integration by parts.

## Stationary path

A stationary path makes the interior coefficient vanish. For the length functional, the stationary paths are straight lines. The slope is fixed by the endpoints.

## Boundary term

The boundary term involves y prime times delta y at the endpoints. If the variation vanishes at the endpoints, the boundary term disappears. This is the standard fixed-endpoint condition.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (the first variation vanishes at a critical curve)

With $J[y]=\int_a^b L(x,y,y')\,dx$ and fixed endpoints, the first variation in the direction $h$ is

$$\delta J(y;h)=\int_a^b\left(\frac{\partial L}{\partial y}-\frac{d}{dx}\frac{\partial L}{\partial y'}\right)h\,dx ,$$

so $y$ is critical for every admissible $h$ exactly when the Euler-Lagrange equation holds.

## Proof

This is the computation of $\frac{d}{d\varepsilon}J[y+\varepsilon h]$ at $\varepsilon=0$, followed by one integration by parts. The boundary term $\left[\frac{\partial L}{\partial y'}h\right]_a^b$ vanishes because $h(a)=h(b)=0$. If the bracket $E(x)$ is nonzero at some point, choose $h$ supported in a small interval around that point with the sign of $E$; then $\delta J(y;h)\ne0$. Conversely if $E\equiv0$ the variation vanishes for every $h$.

## Worked example

For $J[y]=\int_0^1\left(y'^2+2y\right)dx$ with $y(0)=y(1)=0$, find the critical curve and confirm the first variation vanishes there.

**Step 1.** $\partial L/\partial y'=2y'$, $\partial L/\partial y=2$, so the Euler-Lagrange equation is $2y''=2$, i.e. $y''=1$.

**Step 2.** $y=\tfrac{x^2}{2}+Cx+D$ with $D=0$ and $\tfrac12+C=0$, hence $y=\tfrac{x^2-x}{2}$.

**Step 3.** At this curve $y''=1$, so the bracket is $2-2=0$; therefore $\delta J(y;h)=0$ for every admissible $h$.

**Answer.** $y=(x^2-x)/2$ is critical, and $J[y]=-1/12$.

**Check.** Take $h=\sin\pi x$: $\delta J=2\int_0^1 y'h'+2\int_0^1 h=2\left[y'h\right]_0^1-2\int_0^1 y''h+2\int_0^1 h=0-2\int_0^1 h+2\int_0^1 h=0$.

### Common mistake

Concluding that a critical curve minimises. The first variation only tests stationarity; the second variation decides. On $J[y]=\int_0^1 y'^2\,dx$ every straight line is critical, and all of them give the same value, so stationarity alone says nothing about which, if any, is a strict minimum.
