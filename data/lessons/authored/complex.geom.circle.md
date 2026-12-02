# Circles in the complex plane

The set |z-c|=r is a circle centred at c. Squaring the modulus avoids square roots.

## Equation

The circle of radius \(r\) about \(c\) is \(|z-c|^{2}=r^{2}\), which expands to a real quadratic equation.

## Centre and radius

Completing the square recovers the centre and the squared radius from the coefficients.

## Diameter form

If \(p\) and \(q\) are endpoints of a diameter, the centre is their midpoint and the squared radius is a quarter of \(|p-q|^{2}\).

To check your understanding, write the squared equation, complete the square and average the endpoints.

Squaring the modulus turns a circle into an integer equation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a circle is $\lvert z-c\rvert=r$)

The circle of centre $c$ and radius $r>0$ is the set $\lvert z-c\rvert=r$, and every such equation expands to
$$z\overline z-\overline c\,z-c\,\overline z+\lvert c\rvert^{2}-r^{2}=0,$$
an equation with real coefficients and equal coefficients on $z\overline z$ and the constant term difference.

## Proof

$\lvert z-c\rvert^{2}=(z-c)(\overline z-\overline c)=z\overline z-\overline c z-c\overline z+c\overline c$. Setting this equal to $r^{2}$ and collecting constants gives the stated form. Conversely, completing the square in $\lvert z\rvert^{2}-2\operatorname{Re}(\overline c z)+\lvert c\rvert^{2}=r^{2}$ returns $\lvert z-c\rvert^{2}=r^{2}$, so the expanded form and the modulus form describe the same set.

## Worked example

Find the circle through $0$, $1$ and $i$.

**Step 1.** A circle through the origin has the form $z\overline z-\overline c z-c\overline z=0$.

**Step 2.** Write $c=a+bi$. Insert $z=1$: $1-2a=0$, so $a=\tfrac12$.

**Step 3.** Insert $z=i$: $i\overline i-\overline c\,i-ci=1-2b=0$, so $b=\tfrac12$.

**Answer.** $c=\tfrac12+\tfrac12 i$ and $r=\lvert c\rvert=\tfrac{\sqrt2}{2}$, so the circle is $\lvert z-(\tfrac12+\tfrac12 i)\rvert=\tfrac{\sqrt2}{2}$.

**Check.** $\lvert 0-c\rvert=\tfrac{\sqrt2}{2}$, $\lvert 1-c\rvert=\lvert\tfrac12-\tfrac12 i\rvert=\tfrac{\sqrt2}{2}$ and $\lvert i-c\rvert=\lvert-\tfrac12+\tfrac12 i\rvert=\tfrac{\sqrt2}{2}$. All three agree.

### Common mistake

Taking $\lvert c\rvert$ as the radius when the circle does not pass through the origin. The radius is $\sqrt{\lvert c\rvert^{2}-k}$ where $k$ is the constant term.
