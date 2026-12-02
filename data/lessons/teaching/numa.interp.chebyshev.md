# Chebyshev Nodes

**Chebyshev nodes:** a set of interpolation nodes clustered toward the ends of the interval that minimises the largest absolute value of the node product, controlling Runge's phenomenon.

## Clustering toward the ends

Equally spaced nodes are dense in the middle and sparse at the ends, which is exactly where the node product is largest and the interpolant oscillates. Chebyshev nodes are spaced by a cosine rule so that they crowd toward the endpoints and thin out in the middle. The crowding cancels the growth of the derivative term and keeps the error bounded.

## Worked: a bounded error

With Chebyshev nodes the node product has the smallest possible maximum absolute value among all node sets of the same size. The minimax property is the definition of the Chebyshev polynomial, and it makes the node product bounded instead of growing. The interpolant then converges for any function with a little smoothness.

## From theory to practice

Chebyshev nodes are used whenever interpolation or quadrature must be accurate on a fixed interval. The same clustering underlies Chebyshev quadrature and the fast methods for approximating smooth functions. They are the standard answer to the question of where to place sample points.

## Theorem (Chebyshev nodes minimise the node polynomial)

On $[-1,1]$ the monic polynomial of degree $n+1$ with the smallest sup norm is $2^{-n}T_{n+1}(x)$, whose norm is $2^{-n}$; its zeros $x_k=\cos\frac{(2k+1)\pi}{2(n+1)}$ therefore minimise the node factor in the error formula.

## Proof

The Chebyshev polynomial satisfies $T_m(\cos\theta)=\cos m\theta$, so $|T_m|\le1$ on the interval and its leading coefficient is $2^{m-1}$ for $m\ge1$. Dividing by that coefficient gives a monic polynomial with norm $2^{1-m}$. Minimality follows because any monic polynomial of degree $m$ differs from it by a lower-degree polynomial, and the alternation of $T_m$ at its $m+1$ extrema forces any competitor to exceed the norm somewhere.

## Worked example

**Step 1.** For three nodes, $x_k=\cos\frac{(2k+1)\pi}{6}$, giving $0.8660$, $0$, $-0.8660$.
**Step 2.** The node polynomial is $x(x^2-0.75)=x^3-0.75x$, which is monic of degree 3.
**Step 3.** Its derivative $3x^2-0.75$ vanishes at $x=\pm0.5$, where the polynomial equals $\mp0.25$.

**Answer.** node polynomial $x^3-0.75x$ with sup norm exactly $0.25=2^{-2}$.

**Check.** At $x=0.5$: $0.125-0.375=-0.25$, and at $x=-0.5$: $0.25$: both attain the bound.

### Common mistake

using the Chebyshev extrema $\cos(k\pi/n)$ instead of the zeros, which doubles the node count and does not minimise the node polynomial.
