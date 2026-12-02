# The Schwarz-Christoffel mapping

The Schwarz-Christoffel formula maps the upper half-plane conformally onto a polygon.

## Identify the vertices

The preimages of the polygon vertices lie on the real axis. An n-gon has n such prevertices, with one often at infinity. The order of the vertices determines the order of the factors.

## Apply the exponent formula

The derivative is a product of z minus x sub k raised to alpha sub k minus 1. The exponent is the exterior angle divided by pi minus 1. For a right angle the exponent is minus one half.

## Check the mapping

The exponents sum to minus 2 for a bounded polygon. Integrating the derivative gives the map. The constants of integration translate and rotate the polygon.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (The Schwarz–Christoffel formula)

Let $P$ be a polygon with interior angles $\alpha_1\pi,\dots,\alpha_n\pi$ in counterclockwise order and vertices $w_1,\dots,w_n$. Then a conformal map $f$ from the upper half-plane onto the interior of $P$ has the form
$$f(z)=A+C\int^z\prod_{k=1}^{n}(\zeta-x_k)^{\alpha_k-1}\,d\zeta,$$
where $x_1<\cdots<x_n$ are the preimages of the vertices on the real axis, $A,C\in\mathbb{C}$, and the exponents satisfy $\sum_k(\alpha_k-1)=-2$.

## Proof

Near a preimage $x_k$ the boundary of the half-plane makes a straight angle $\pi$, while the polygon's boundary turns through $\alpha_k\pi$, so the map must behave like $(z-x_k)^{\alpha_k}$ there; its derivative therefore behaves like $(z-x_k)^{\alpha_k-1}$. Dividing $f'$ by the product of these local factors leaves a function with no zeros and no poles in the closed half-plane, hence $f'(z)=C\prod_k(z-x_k)^{\alpha_k-1}$ for a constant $C$ by the argument principle applied to the logarithm. The exponent sum condition follows from the behaviour at $z=\infty$: the polygon closes up, so the total turning is $2\pi$, that is $\sum_k(1-\alpha_k)=2$. Integrating gives the formula.

## Worked example

Map the upper half-plane onto an equilateral triangle with vertices at the images of $0$, $1$ and $\infty$.

**Step 1.** Each interior angle is $\pi/3$, so $\alpha_k=\tfrac13$ and each exponent is $\alpha_k-1=-\tfrac23$.

**Step 2.** The exponent sum is $-2$, as required: $-\tfrac23-\tfrac23-\tfrac23=-2$, the third term coming from the preimage at $\infty$.

**Step 3.** Write the map as
$$f(z)=\int_0^z\zeta^{-2/3}(1-\zeta)^{-2/3}\,d\zeta .$$

**Step 4.** The side length is $f(1)=B(\tfrac13,\tfrac23)=\dfrac{\Gamma(\frac13)\Gamma(\frac23)}{\Gamma(1)}=\dfrac{\pi}{\sin(\pi/3)}=\dfrac{2\pi}{\sqrt3}\approx3.6276$.

**Answer.** $f$ maps the half-plane onto an equilateral triangle of side $2\pi/\sqrt3$, with $f(0)=0$, $f(1)=2\pi/\sqrt3$ and the third vertex at $f(\infty)=\tfrac{\pi}{\sqrt3}+i\pi$.

**Check.** The three interior angles sum to $\pi$, as a triangle's must, and the reflection formula $\Gamma(\tfrac13)\Gamma(\tfrac23)=\pi/\sin(\pi/3)$ gives the side length $3.6276$; the altitude then measures $\tfrac{\sqrt3}{2}\cdot3.6276=3.1416=\pi$, matching the imaginary coordinate of the third vertex.

### Common mistake

Choosing exponents that do not sum to $-2$. Three right angles, for instance, give $\alpha_k=\tfrac12$ and a sum of $-\tfrac32$; the integral then fails to close, describing an unbounded wedge rather than a triangle. The closing condition $\sum_k(1-\alpha_k)=2$ is the first thing to check.
