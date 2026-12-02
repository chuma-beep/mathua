# Fixed points of Möbius transformations

A **Möbius transformation** is \(f(z) = \frac{az+b}{cz+d}\) with \(ad - bc \neq 0\), and a **fixed point** is a \(z\) with \(f(z) = z\). Setting the two equal clears the denominator into a quadratic, so a Möbius transformation has at most two fixed points.

## Setting z equal to f(z)

The equation \(z = \frac{az+b}{cz+d}\) becomes \(z(cz+d) = az+b\) once the denominator is cleared, and that is \(cz^2 + (d-a)z - b = 0\).

The coefficient of \(z^2\) is \(c\). When \(c = 0\) the map is affine and the equation is linear, with one fixed point unless the map is the identity.

## The quadratic that follows

For \(f(z) = \frac{2z+3}{z+4}\): \(z(z+4) = 2z+3\), so \(z^2 + 2z - 3 = 0\), and the roots are 1 and \(-3\).

The two roots are the fixed points, and they can be real, complex, or a repeated pair. A repeated fixed point is called parabolic, and the map is then conjugate to a translation.

## Choosing the root

When a question asks for one fixed point, the rule that selects it has to be stated: "the one with the larger real part" is a total order on two distinct roots unless they share a real part, and then the imaginary part decides.

For the example above the larger real part belongs to 1, so the answer is 1, not \(-3\). The choice matters because the two points are different answers to the same equation.

## Theorem (Fixed points and the multiplier classify a Möbius map)

Let $T(z)=\dfrac{az+b}{cz+d}$ with $ad-bc\neq0$ and $c\neq 0$. Its fixed points solve $cz^2+(d-a)z-b=0$, so there are two of them counted with multiplicity, and at a fixed point $\zeta$ the derivative $T'(\zeta)=\dfrac{ad-bc}{(c\zeta+d)^2}$ is the multiplier. The map is parabolic when the two fixed points coincide, and otherwise elliptic, hyperbolic or loxodromic according to whether the multiplier has modulus $1$, positive real value, or neither.

## Proof

Fixed points satisfy $z(cz+d)=az+b$, that is $cz^2+(d-a)z-b=0$, a quadratic unless $c=0$; in the latter case $T$ is affine and fixes $\infty$ together with the solution of $(a-d)z=b$. Differentiating the quotient gives $T'(z)=\dfrac{a(cz+d)-c(az+b)}{(cz+d)^2}=\dfrac{ad-bc}{(cz+d)^2}$. At a fixed point $\zeta$, conjugating $T$ by the Möbius map $S$ that sends $\zeta$ to $0$ and the other fixed point to $\infty$ produces a linear map $w\mapsto \lambda w$ whose $\lambda$ is exactly $T'(\zeta)$; a linear map with $|\lambda|=1$ is a rotation, with $\lambda>0$ a dilation, and otherwise a simultaneous rotation and dilation, which gives the classification.

## Worked example

Classify $T(z)=\dfrac{2z+1}{z+2}$.

**Step 1.** Fixed points: $z(z+2)=2z+1$ gives $z^2=1$, so $\zeta=\pm 1$; the two are distinct, so $T$ is not parabolic.

**Step 2.** Multipliers: $ad-bc=4-1=3$ and $T'(z)=\dfrac{3}{(z+2)^2}$, so $T'(1)=\dfrac{3}{9}=\dfrac13$ and $T'(-1)=\dfrac{3}{1}=3$.

**Step 3.** Both multipliers are real and positive, and one is greater than 1, so the map pushes points away from $-1$ and towards $1$.

**Answer.** $T$ is hyperbolic with fixed points $1$ and $-1$ and multipliers $\tfrac13$ and $3$.

**Check.** $T(0)=\tfrac12$, which lies between the fixed points and closer to $1$ than $0$ was, and $T(10)=\tfrac{21}{12}=1.75$, again between $1$ and $10$ and closer to $1$, so the flow indeed runs towards the fixed point with the smaller multiplier.

### Common mistake

Reading the trace of the matrix as the multiplier. The trace classifies a map only up to conjugation, and the actual multiplier depends on the fixed point: here the trace is 4 and $\operatorname{tr}^2/\det=16/3>4$, which says hyperbolic, but the two multipliers are $3$ and $1/3$, not 4.
