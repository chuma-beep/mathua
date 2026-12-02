# The discriminant

The discriminant b^2-4ac decides whether a quadratic has distinct roots, a double root or a conjugate pair.

## Formula

For \(az^{2}+bz+c\) the discriminant is \(\Delta=b^{2}-4ac\).

## Sign

A positive discriminant gives two real roots, a negative one gives a conjugate pair and zero gives a double root.

## Double roots

A double root occurs exactly when the discriminant vanishes, and then the root is \(-b/(2a)\).

To check your understanding, square the linear coefficient, test the sign and set the discriminant to zero.

One integer decides the entire root picture of a quadratic.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (discriminant and repeated roots)

For a quadratic $az^2+bz+c$, the discriminant $\Delta = b^2 - 4ac$ satisfies: $\Delta \ne 0$ iff the two roots are distinct, and $\Delta$ is proportional to $\prod_{i<j}(r_i - r_j)^2$; for the quadratic that product of squared differences equals $\Delta/a^2$.

## Proof

The roots are $r_\pm = \frac{-b \pm \sqrt{\Delta}}{2a}$, so they coincide exactly when $\Delta = 0$. Also $(r_+ - r_-)^2 = \left(\frac{2\sqrt\Delta}{2a}\right)^2 = \Delta/a^2$.

## Worked example

For which $k$ does $z^2 + (k-1)z + k + 1$ have a repeated root?

**Step 1.** $\Delta = (k-1)^2 - 4(k+1) = k^2 - 2k + 1 - 4k - 4 = k^2 - 6k - 3$.

**Step 2.** Set $\Delta = 0$: $k = \dfrac{6 \pm \sqrt{36+12}}{2} = 3 \pm 2\sqrt3$.

**Step 3.** At $k = 3 + 2\sqrt3 \approx 6.464$ the repeated root is $-(k-1)/2 = -(2+2\sqrt3)/2 \approx -2.732$.

**Answer.** $k = 3 \pm 2\sqrt3$.

**Check.** Substituting $k = 3+2\sqrt3$ gives $\Delta = 0$ by construction, and the double root $-(k-1)/2$ satisfies the equation since $(z-r)^2$ has $z$-coefficient $-2r = -(k-1)$.

### Common mistake

Confusing the condition for real roots with the condition for a repeated root. $\Delta > 0$ means distinct real roots, $\Delta = 0$ a repeated real root, $\Delta < 0$ a conjugate pair; only $\Delta = 0$ gives repetition.
