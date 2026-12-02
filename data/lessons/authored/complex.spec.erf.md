# The error function

The error function is the integral of the Gaussian, with values pinned at zero and infinity.

## Definition

\(\operatorname{erf}(z)=\frac{2}{\sqrt{\pi}}\int_{0}^{z}e^{-t^{2}}dt\).

## Special values

\(\operatorname{erf}(0)=0\), \(\operatorname{erf}(\infty)=1\) and \(\operatorname{erf}(-z)=-\operatorname{erf}(z)\).

## Gaussian integral

The total Gaussian integral is \(\sqrt{\pi}\), which is exactly the normalisation in the definition.

To check your understanding, write the integral, use the origin and integrate the Gaussian.

The error function is the Gaussian integral with its total mass normalised to one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the error function is entire)

$\operatorname{erf}(z) = \dfrac{2}{\sqrt\pi}\int_0^z e^{-t^2}dt$ defines an entire function with power series
$$\operatorname{erf}(z) = \frac{2}{\sqrt\pi}\sum_{n\ge0}\frac{(-1)^n z^{2n+1}}{n!\,(2n+1)},$$
whose radius of convergence is infinite.

## Proof

$e^{-t^2}$ is entire, so it has a primitive on $\mathbb{C}$ and the integral is path independent. Substituting the series $e^{-t^2} = \sum (-1)^n t^{2n}/n!$ and integrating term by term (uniform convergence on compact sets) gives the displayed series. Its coefficients satisfy $|a_n|^{1/n} \sim (1/n!)^{1/n} \to 0$, so $R = \infty$.

## Worked example

Estimate $\operatorname{erf}(1)$ from the series and compare with the known value.

**Step 1.** $\dfrac{2}{\sqrt\pi}\left(1 - \dfrac{1}{3} + \dfrac{1}{10} - \dfrac{1}{42} + \dfrac{1}{216}\right)$.

**Step 2.** The bracket is $1 - 0.33333 + 0.1 - 0.02381 + 0.00463 = 0.74749$.

**Step 3.** Times $2/\sqrt\pi \approx 1.12838$ gives $0.84345$.

**Answer.** $\approx 0.8434$, against the true $0.84270$.

**Check.** The next term $-\frac{1}{1320} \approx -0.00076$ times $1.128$ is $-0.00086$, which moves the estimate to $0.8426$, matching the reference value.

### Common mistake

Treating $\operatorname{erf}$ as having a branch cut because it is written as an integral. The integrand $e^{-t^2}$ is entire and has no singularities, so the integral depends only on the endpoints and defines an entire function.
