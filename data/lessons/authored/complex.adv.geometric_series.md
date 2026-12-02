# Complex geometric series

The series \(1 + r + r^2 + \cdots\) converges exactly when \(|r| < 1\), and then its sum is \(\frac{1}{1-r}\). Complex ratios are no different: the convergence test is on the modulus, and the sum is found by the same algebra as in the real case.

## Convergence by modulus

The partial sums are \(\frac{1 - r^{n+1}}{1-r}\), and \(r^{n+1}\to 0\) exactly when \(|r| < 1\). That is a statement about distance from the origin, so a complex ratio with modulus one half converges even though it rotates at every step.

For \(r = i/2\) the modulus is \(1/2 < 1\), so the series converges, and the sum is a complex number rather than a real one.

## The sum formula

The formula \(S = \frac{1}{1-r}\) is valid for complex \(r\) with \(|r|<1\), and it is the analytic continuation of the polynomial identity \(1 + r + \cdots + r^n = \frac{1-r^{n+1}}{1-r}\).

For \(r = i/2\): \(1 - r = 1 - i/2\), and the sum is \(\frac{1}{1 - i/2} = \frac{2}{2 - i}\).

## Dividing by a conjugate

To write the sum as \(a + bi\), multiply above and below by the conjugate of the denominator: \(\frac{2(2+i)}{(2-i)(2+i)} = \frac{4 + 2i}{5} = \frac{4}{5} + \frac{2}{5}i\).

The denominator is the squared modulus of \(1-r\), which is never zero when \(|r|<1\). The answer has rational parts whenever \(r\) does, which is why these questions are exact rather than approximate.

## Theorem (geometric series in the complex plane)

For $|z|<1$ the series $\sum_{n\ge0}z^n$ converges absolutely to $1/(1-z)$, and for $|z|>1$ it diverges.

## Proof

The partial sum identity $(1-z)\sum_{n=0}^{N}z^n=1-z^{N+1}$ gives $\sum_{n=0}^{N}z^n=(1-z^{N+1})/(1-z)$ for $z\ne1$. If $|z|<1$ then $|z|^{N+1}\to0$, so the partial sums converge to $1/(1-z)$; absolute convergence follows from $\sum|z|^n$ being a convergent real geometric series. If $|z|>1$ then $|z|^n\to\infty$ and the terms do not tend to zero, so the series diverges. On $|z|=1$ the terms have modulus $1$ and again do not tend to zero.

## Worked example

Sum $\sum_{n\ge0}\left(\frac{1+i}{2}\right)^n$.

**Step 1.** $z=\frac{1+i}{2}$ has $|z|=\frac{\sqrt2}{2}\approx0.707<1$, so the series converges to $1/(1-z)$.

**Step 2.** $1-z=1-\frac{1+i}{2}=\frac{1-i}{2}$.

**Step 3.** So the sum is $\dfrac{2}{1-i}=\dfrac{2(1+i)}{2}=1+i$.

**Answer.** $\sum_{n\ge0}\left(\frac{1+i}{2}\right)^n=1+i$.

**Check.** The first terms are $1+\frac{1+i}{2}+\frac{i}{2}+\cdots=1+0.5+0.5i+0.5i+\cdots$, whose real parts approach $1$ and imaginary parts $1$, consistent with $1+i$; and $|z|<1$ guarantees convergence.

### Common mistake

The formula $1/(1-z)$ is only valid inside the unit disc; using it outside gives a finite number for a divergent series. At $z=2$ the formula gives $-1$ while the series $1+2+4+\cdots$ diverges; the correct reading is that $1/(1-z)$ is the analytic continuation of the sum, not its value.
