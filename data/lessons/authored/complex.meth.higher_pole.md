# Poles of higher order

A pole of order m needs the coefficient of (z-c)^{-1} in the Laurent expansion.

## Order

A pole has order \(m\) when the denominator vanishes to order \(m\) and the numerator does not.

## Coefficient index

In the Laurent series the residue is the coefficient of \((z-c)^{-1}\), the term with exponent minus one.

## Simple case

Order one reduces to the simple-pole formula, and order two needs one derivative of the numerator.

To check your understanding, factor the denominator, expand in powers and reduce to order one.

Higher-order poles are handled by reading one Laurent coefficient.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (residue at a pole of order $m$)

If $f$ has a pole of order $m$ at $a$, then
$$\operatorname{Res}(f,a) = \frac{1}{(m-1)!}\lim_{z\to a}\frac{d^{m-1}}{dz^{m-1}}\Big[(z-a)^m f(z)\Big].$$

## Proof

The Laurent expansion near $a$ is $f(z) = \sum_{n=-m}^{\infty} c_n (z-a)^n$ with $c_{-m} \ne 0$. Multiply by $(z-a)^m$:
$$(z-a)^m f(z) = c_{-m} + c_{-m+1}(z-a) + \cdots + c_{-1}(z-a)^{m-1} + O\big((z-a)^m\big).$$
Differentiating $m-1$ times kills all powers below $m-1$ and multiplies the $c_{-1}$ term by $(m-1)!$; all remaining terms still carry a factor of $(z-a)$. Letting $z \to a$ leaves $(m-1)!\,c_{-1}$, and $c_{-1} = \operatorname{Res}(f,a)$.

## Worked example

Find $\operatorname{Res}\!\left(\dfrac{e^z}{(z-1)^3}, 1\right)$.

**Step 1.** The pole has order $m = 3$, since $e^z$ is nonzero at $1$.

**Step 2.** $(z-1)^3 f(z) = e^z$, whose second derivative is $e^z$.

**Step 3.** $\operatorname{Res} = \frac{1}{2!}\lim_{z\to1} e^z = \frac{e}{2} \approx 1.3591$.

**Answer.** $e/2$.

**Check.** With $w = z-1$, $e^{1+w}/w^3 = e(w^{-3} + w^{-2} + \tfrac12 w^{-1} + \cdots)$, so the coefficient of $w^{-1}$ is $e/2$.

### Common mistake

Using the simple-pole rule $\lim (z-a)f(z)$ for a higher pole. Here that limit is infinite, not $e/2$; the factor $1/(m-1)!$ and the derivatives are not optional.
