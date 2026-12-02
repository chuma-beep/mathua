# Branch cuts

A multivalued function needs a cut joining its branch points before a single-valued branch can be chosen.

## Branch points

A branch point is a point around which the function changes value after one loop, as zero and infinity do for the logarithm.

## Cuts

A cut is a curve joining branch points that the domain avoids, so the remaining region is simply connected.

## Principal branch

On the cut plane the principal argument lies in a fixed interval, which fixes the logarithm and every power.

To check your understanding, locate a branch point, join the branch points and fix the argument range.

A branch cut turns a multivalued expression into a function.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (existence of a logarithm on a simply connected domain)

Let $\Omega$ be simply connected and $0 \notin \Omega$. Then there is an analytic $L$ on $\Omega$ with $e^{L(z)} = z$. Any two such branches differ by a constant $2\pi i k$.

## Proof

Fix $z_0 \in \Omega$ and set $L(z) = \int_{z_0}^{z} \frac{d\zeta}{\zeta}$. The integral is path independent because $1/\zeta$ is analytic on the simply connected $\Omega$, and $L'(z) = 1/z$. Then
$$\frac{d}{dz}\left(\frac{e^{L(z)}}{z}\right) = \frac{e^{L(z)}L'(z) z - e^{L(z)}}{z^2} = 0,$$
so $e^{L(z)}/z$ is constant, equal to $e^{L(z_0)}/z_0$; choose the additive constant so the value is $1$. Two branches differ by a function whose exponential is $1$, hence by $2\pi i k$.

## Worked example

On $\mathbb{C}\setminus(-\infty,0]$ take the principal branch $\operatorname{Log}$ with imaginary part in $(-\pi,\pi)$. Evaluate $\operatorname{Log}(-1+i)$.

**Step 1.** $|-1+i| = \sqrt2$, so $\operatorname{Re}\operatorname{Log} = \tfrac12\ln 2$.

**Step 2.** The argument of $-1+i$ is $3\pi/4$, which lies in $(-\pi,\pi)$.

**Step 3.** $\operatorname{Log}(-1+i) = \tfrac12\ln 2 + \tfrac{3\pi i}{4}$, and $\sqrt{-1+i} = \exp(\tfrac12\operatorname{Log}(-1+i)) = 2^{1/4}e^{3\pi i/8}$.

**Answer.** $\tfrac12\ln 2 + \tfrac{3\pi i}{4}$.

**Check.** $e^{\frac12\ln 2} = \sqrt 2$ and $e^{3\pi i/4} = -\tfrac{\sqrt2}{2} + \tfrac{\sqrt2}{2}i$; the product is $-1+i$.

### Common mistake

Treating $\arg$ as a continuous function on $\mathbb{C}\setminus\{0\}$. Going once around the origin the argument rises to $\pi$ and returns at $-\pi$: the jump of $2\pi$ is exactly why the cut is unavoidable, and why $\operatorname{Log}(zw) = \operatorname{Log}z + \operatorname{Log}w$ can fail by $2\pi i$.
