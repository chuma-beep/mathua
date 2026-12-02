# The zeta functional equation

The functional equation relates the zeta function at s to its value at one minus s. It is the symmetry that organises the whole critical strip.

## The completed function

Multiplying the zeta function by a gamma factor and a power of pi produces a function invariant under s to one minus s.

## The exponent

The power of pi in the completed function is s over two. For an integer s, the numerator of that exponent is s itself.

## Consequences

The symmetry forces the trivial zeros and constrains the nontrivial ones. It also converts growth on the right into growth on the left.

To check your understanding, build the gamma factor, read the exponent and force a trivial zero.

The functional equation is a reflection symmetry, and every factor in it is there to make the reflection exact.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the functional equation)

For all $s$,
$$\zeta(s)=2^{s}\pi^{s-1}\sin\!\left(\frac{\pi s}{2}\right)\Gamma(1-s)\,\zeta(1-s).$$

## Proof

Let $\theta(t)=\sum_{n\in\mathbb Z}e^{-\pi n^2t}$. Poisson summation gives the modular relation $\theta(t)=t^{-1/2}\theta(1/t)$, from which the completed function
$$\xi(s)=\pi^{-s/2}\Gamma\!\left(\frac{s}{2}\right)\zeta(s)=\int_0^\infty\left(\theta(t)-1\right)t^{s/2}\frac{dt}{t}/2$$
is invariant under $s\mapsto1-s$ once the integral is split at $t=1$ and $t\mapsto1/t$ applied to one half. Solving for $\zeta(s)$ and using the duplication formula for $\Gamma$ produces the stated form; the sine factor contributes the trivial zeros at the negative even integers.

### Common mistake

Dropping the sine factor and concluding $\zeta(s)=\zeta(1-s)$: the sine supplies the trivial zeros and the sign structure of the reflection.

## Worked example

**Step 1.** Put $s=-1$ in $\zeta(s)=2^{s}\pi^{s-1}\sin(\tfrac{\pi s}{2})\Gamma(1-s)\zeta(1-s)$.

**Step 2.** Left side: $\zeta(-1)=-\tfrac1{12}$.

**Step 3.** Right side: $2^{-1}\pi^{-2}\sin(-\tfrac{\pi}{2})\Gamma(2)\zeta(2)=\tfrac12\cdot\tfrac1{\pi^2}\cdot(-1)\cdot1\cdot\tfrac{\pi^2}{6}$.

**Answer.** The product is $-\tfrac{1}{12}$, equal to $\zeta(-1)$.

**Check.** At $s=-2$ the sine factor is $\sin(-\pi)=0$ while $\Gamma(3)=2$ is finite, so $\zeta(-2)=0$: the negative even integers are the trivial zeros.
