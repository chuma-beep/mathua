# Zeta at even integers

At even integers the zeta function is a rational multiple of pi^{2n}, and the rational number is built from Bernoulli numbers.

## Values

\(\zeta(2)=\pi^{2}/6\), \(\zeta(4)=\pi^{4}/90\) and in general \(\zeta(2n)\) is \(\pi^{2n}\) times a rational number.

## Denominators

The denominator comes from the Bernoulli number \(B_{2n}\) and a factorial, so it grows quickly with \(n\).

## Trivial zeros

At negative even integers the zeta function vanishes, which is why those zeros are called trivial.

To check your understanding, read the value at two, use the Bernoulli number and test a negative even integer.

Even zeta values are rational multiples of powers of pi.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (even zeta values)

For $k \ge 1$,
$$\zeta(2k) = \frac{(-1)^{k+1}B_{2k}(2\pi)^{2k}}{2(2k)!},$$
so in particular $\zeta(2) = \dfrac{\pi^2}{6}$, $\zeta(4) = \dfrac{\pi^4}{90}$, $\zeta(6) = \dfrac{\pi^6}{945}$.

## Proof

Expand $\pi\cot(\pi z) = \frac1z - 2\sum_{n\ge1}\zeta(2n)z^{2n-1}$, which follows from the partial fractions of $\cot$ and expansion of each $1/(z^2 - n^2)$. On the other hand $\pi\cot(\pi z)$ has the Laurent expansion $\frac1z - \sum_{k\ge1}\frac{2^{2k}B_{2k}\pi^{2k}}{(2k)!}z^{2k-1}$ obtained from $z e^{z}/(e^z-1)$ with $z \mapsto 2\pi i z$. Comparing coefficients of $z^{2n-1}$ gives the formula.

## Worked example

Evaluate $\displaystyle\sum_{n\ge1}\frac{1}{n^2}$ and check the first two terms.

**Step 1.** With $k=1$, $B_2 = 1/6$, so $\zeta(2) = \dfrac{(-1)^2 (1/6)(2\pi)^2}{2\cdot2} = \dfrac{(1/6)\cdot4\pi^2}{4} = \dfrac{\pi^2}{6}$.

**Step 2.** Numerically $\pi^2/6 \approx 1.644934$.

**Step 3.** Partial sums: $1 + 0.25 = 1.25$, $+0.1111 = 1.3611$, $+0.0625 = 1.4236$, approaching $1.6449$.

**Answer.** $\pi^2/6$.

**Check.** With $k=2$: $B_4 = -1/30$, giving $\zeta(4) = \dfrac{(-1)^3(-1/30)(2\pi)^4}{2\cdot24} = \dfrac{(1/30)\cdot16\pi^4}{48} = \dfrac{\pi^4}{90}$, and $\pi^4/90 \approx 1.0823$ exceeds $\zeta(2)$, as it must.

### Common mistake

Assuming every $\zeta(2k)$ is a rational multiple of $\pi^{2k}$ with a positive rational, and every $\zeta(2k+1)$ similarly. The odd values are not known to be of this form; $\zeta(3)$ is irrational (Apéry) but not a rational multiple of $\pi^3$.
