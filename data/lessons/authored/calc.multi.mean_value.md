# The mean value property

A harmonic function equals its average over every circle or sphere centered at the point. This property characterizes harmonic functions among continuous functions.

## Average on a circle

For a harmonic function, the average of its values on a circle is the value at the center. For a linear function, the deviations from the center cancel in pairs. The radius does not change the average.

## Value at the centre

The center value is the common average. This gives a way to recover an interior value from boundary data. It also explains why harmonic functions cannot have interior peaks.

## Four cardinal points

Averaging the values at four equally spaced points on a circle gives the same center value for a linear harmonic function. This is a discrete shadow of the mean value property.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (mean value property)

Let $u$ be harmonic on a disc $B(a, R)$. Then for every $0 < r < R$,

$$u(a) = \frac{1}{2\pi}\int_0^{2\pi} u(a + re^{i\theta})\,d\theta,$$

that is, the value at the centre equals the average on each circle around it. Averaging once more gives the same value as the average over the disc.

## Proof

Write $A(r) = \frac{1}{2\pi}\int_0^{2\pi} u(a + re^{i\theta})\,d\theta$. Differentiate under the integral and use the chain rule:

$$A'(r) = \frac{1}{2\pi}\int_0^{2\pi} \nabla u(a + re^{i\theta})\cdot e^{i\theta}\,d\theta = \frac{1}{2\pi r}\int_{|x-a| = r} \partial_\nu u\,ds.$$

The last integral is the flux of $\nabla u$ through the circle, and by the divergence theorem it equals $\int_{|x-a|<r}\Delta u = 0$. So $A$ is constant, and $A(r) \to u(a)$ as $r \to 0$ by continuity.

## Worked example

Let $u(x,y) = x^2 - y^2 + 3$ on the unit disc.

**Step 1.** Check harmonicity: $\Delta u = 2 - 2 = 0$.

**Step 2.** Compute the value at the centre: $u(0,0) = 3$.

**Step 3.** Average on the circle of radius $r$: $u(r\cos\theta, r\sin\theta) = r^2\cos 2\theta + 3$, and $\frac{1}{2\pi}\int_0^{2\pi}\cos 2\theta\,d\theta = 0$.

**Answer.** The average is $3$ for every $r$, matching $u(0,0)$.

**Check.** At $r = 1$ the circle integral is $\int_0^{2\pi}(3 + \cos 2\theta)\,d\theta = 6\pi$, and $6\pi/2\pi = 3$.

### Common mistake

The property is one-directional in the hypotheses: a function can have this averaging property at a single point without being harmonic everywhere. It is the conjunction over all small circles that carries the information.
