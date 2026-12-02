# Mordell equations

A Mordell equation writes y squared as x cubed plus a constant. It defines an elliptic curve, and its integer points are finite by Siegel's theorem.

## The curve

The equation y squared equals x cubed plus k is an elliptic curve when the right side has distinct roots. The constant k controls the shape and the discriminant.

## The discriminant

The discriminant of x cubed plus k is minus twenty-seven k squared. The discriminant of the elliptic curve multiplies that by minus sixteen.

## Integral points

Siegel proved that only finitely many integer points lie on such a curve. Finding them all still requires a separate computation for each k.

To check your understanding, evaluate the right side, cube the constant and state finiteness.

Mordell equations are the simplest elliptic curves, and their integral points are finite but not uniformly bounded.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Mordell curve $y^2=x^3-2$)

The integer solutions of $y^2=x^3-2$ are $(3,\pm5)$.

## Proof

Work in $\mathbb Z[\sqrt{-2}]$, which is Euclidean for the norm $a^2+2b^2$ and therefore a unique factorisation domain. The equation reads $(y+\sqrt{-2})(y-\sqrt{-2})=x^3$; the two factors are coprime up to units because any common divisor divides $2\sqrt{-2}$, and the case analysis on the parity of $x$ removes that possibility. Hence each factor is a cube up to a unit: $y+\sqrt{-2}=(a+b\sqrt{-2})^3$. Comparing coefficients gives $1=b(3a^2-2b^2)$, so $b=\pm1$; then $3a^2-2b^2=\pm1$ with $b=1$ gives $3a^2=3$, $a=\pm1$, whence $y=a^3-6ab^2=\pm1\mp6=\pm5$ and $x=a^2+2b^2=3$.

## Worked example

$x=3$: $27-2=25=5^2$, so $(3,5)$ and $(3,-5)$ are solutions. Test neighbours: $x=1$ gives $-1$, no square; $x=2$ gives $6$, not a square; $x=3$ gives $25$, a square; $x=4$ gives $62$; $x=5$ gives $123$; $x=11$ gives $1329$, not a square. The theorem says no later $x$ succeeds either.

**Check.** $5^2=25=3^3-2$, and the factorisation argument shows every solution of this curve is that one.

### Common mistake

Assuming a finite solution set comes from a bound rather than from arithmetic in a ring of integers. Uniqueness of factorisation in $\mathbb Z[\sqrt{-2}]$ is the whole content; without it the same manipulation proves nothing.
