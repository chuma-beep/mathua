# Triple integrals over a box

## Three nested integrals

An integral over a rectangular box is three ordinary integrals applied in turn:

\[\int_0^a\!\int_0^b\!\int_0^c f(x,y,z)\,dz\,dy\,dx.\]

Each inner integral produces a function of the remaining variables, so the work is to choose an order that leaves the easiest integrand at each stage.

## Separating the integrand

When the integrand does not depend on a variable, that variable's integral is just the length of its interval. For \(f(x,y,z) = x\) over a box of side lengths \(a\), \(b\) and \(c\), the integrals in \(z\) and \(y\) contribute \(c\) and \(b\), leaving \(bc\int_0^a x\,dx = bca^2/2\). At \(a = 4\), \(b = 2\), \(c = 3\) that is \(2 \cdot 3 \cdot 16/2 = 48\).

A product integrand \(g(x)h(y)k(z)\) separates completely, so the triple integral is the product of three single integrals, which is the same factoring that makes a continuous joint distribution independent.

## Volumes from the constant integrand

With the integrand 1, the triple integral is the volume of the region, and over a box that is the product of the side lengths. Every other use is a weighted volume: density integrated over a solid gives its mass, and \(x\) integrated over it gives the first moment that locates the centre of mass.

## Theorem (Fubini on a box)

If $f$ is continuous on the box $B=[a,b]\times[c,d]\times[e,h]$, then
$$\iiint_B f\,dV=\int_a^b\!\!\int_c^d\!\!\int_e^h f(x,y,z)\,dz\,dy\,dx,$$
and the three orders of integration agree.

## Proof

Apply Fubini in two stages. For each fixed $x$, the function $(y,z)\mapsto f(x,y,z)$ is continuous on the rectangle $[c,d]\times[e,h]$, so it is integrable there and its double integral equals the iterated integral in $y$ and $z$. Call that value $F(x)$; uniform continuity of $f$ on the compact box makes $F$ continuous on $[a,b]$. Fubini on $[a,b]$ then gives $\iiint_B f=\int_a^b F(x)\,dx$. Repeating the argument with the variables in another order produces the same number, because each order equals the common Riemann integral over the box.

## Worked example

Compute $\iiint_B xyz\,dV$ over $B=[0,1]\times[0,2]\times[0,3]$.

**Step 1.** Because the integrand is a product and the box is a product, separate:
$$\iiint_B xyz\,dV=\left(\int_0^1 x\,dx\right)\left(\int_0^2 y\,dy\right)\left(\int_0^3 z\,dz\right).$$

**Step 2.** Evaluate the three factors: $\tfrac12$, $2$, $\tfrac92$.

**Step 3.** Multiply: $\tfrac12\cdot 2\cdot\tfrac92=\tfrac92$.

**Answer.** $\iiint_B xyz\,dV=\tfrac92$.

**Check.** Integrate in the order $z,y,x$ directly: $\int_0^3 z\,dz=\tfrac92$, then $\int_0^2 y\,dy=2$, then $\int_0^1 x\,dx=\tfrac12$, product $\tfrac92$.

### Common mistake

Separating a product only when the region is also a product. For $f(x,y)=xy$ over a triangle, $\left(\int x\right)\left(\int y\right)$ over the separate ranges is wrong because the ranges are coupled.
