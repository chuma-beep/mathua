# Power Series and Radius of Convergence

**Power series:** An $f$ analytic at $z_0$ expands as $\sum a_n(z-z_0)^n$ converging in the disk out to the nearest singularity. The radius comes from Hadamard's formula $1/R=\limsup |a_n|^{1/n}$; inside the disk the series differentiates term by term.

## Worked: radius of one over one minus z

Find the radius of $\sum z^n$ at 0:
1. Sum the geometric series: it equals $1/(1-z)$ for $|z| < 1$.
2. Locate the nearest singularity: a pole at $z=1$, distance 1 from 0.
3. Read the radius: $R=1$, and the series diverges for $|z| > 1$.

So the radius is the distance to the nearest singularity: the series converges exactly until it hits the first obstruction.

## Worked: e to the z has infinite radius

Find the radius of $\sum z^n/n!$ at 0:
1. Apply the ratio test: $|a_{n+1}/a_n|=1/(n+1)$, tending to 0.
2. Read the radius: $R=\infty$.
3. Match the function: $e^z$ is entire, with no finite singularity to stop at.

So entire functions have everywhere-convergent Taylor series; finite radius always signals a hidden singularity at exactly that distance.

## Worked: differentiating the geometric series

Differentiate $\sum z^n=1/(1-z)$ term by term for $|z| < 1$:
1. Differentiate inside: $\sum n z^{n-1}$ for $n \ge 1$.
2. Differentiate the sum: the derivative of $1/(1-z)$ is $1/(1-z)^2$.
3. Equate: $\sum n z^{n-1}=1/(1-z)^2$ on the same disk.

So uniform convergence on smaller disks justifies termwise differentiation; analytic continuation then extends identities like this one beyond the original disk through overlapping disks.

## Theorem (power series and radius of convergence)

For a power series $\sum_{n\ge0} a_n (z-a)^n$ define $R^{-1} = \limsup_{n\to\infty}|a_n|^{1/n}$. The series converges absolutely for $|z-a| < R$ and diverges for $|z-a| > R$; on $|z-a| = R$ either behaviour is possible. Inside the disc the sum is analytic, with derivative given by term-by-term differentiation.

## Proof

Apply the root test to the absolute series: $\limsup |a_n(z-a)^n|^{1/n} = |z-a|/R$, so convergence holds when $|z-a| < R$. For analyticity, term-by-term differentiation is justified by uniform convergence on $|z-a| \le \rho < R$, which follows from the same estimate with ratio $\rho/R < 1$. The differentiated series has the same radius because $n^{1/n} \to 1$.

## Worked example

Find the radius of convergence of $\displaystyle\sum_{n\ge0}\frac{n^2}{2^n}z^n$ and sum it on its disc.

**Step 1.** $|a_n|^{1/n} = (n^2)^{1/n}/2 \to 1/2$, so $R = 2$.

**Step 2.** Sum: with $x = z/2$ and using $\sum n^2 x^n = x(1+x)/(1-x)^3$, we get $\sum \frac{n^2}{2^n}z^n = \frac{(z/2)(1+z/2)}{(1-z/2)^3}$.

**Step 3.** At $z = 1$: the closed form gives $\tfrac{1}{2}\cdot\tfrac32 / (1/2)^3 = 6$, and indeed $\sum n^2/2^n = 6$.

**Answer.** $R = 2$, sum $\dfrac{z(2+z)/4}{(1 - z/2)^3}$.

**Check.** The ratio test gives $|a_{n+1}/a_n| = \frac{(n+1)^2}{2n^2} \to 1/2$, the same radius.

### Common mistake

Assuming convergence at the boundary point $|z-a| = R$. For $\sum z^n/n$ the radius is $1$, the series diverges at $z=1$ and converges at $z=-1$; the boundary needs its own test.
