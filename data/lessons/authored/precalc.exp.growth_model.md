# Exponential growth and decay models

## Repeated multiplication

When a quantity multiplies by the same factor in every period, its size after \(t\) periods is

\[
P(t) = P_0 \cdot a^t.
\]

A culture that doubles every hour is multiplied by \(2^t\) over \(t\) hours, which is why its numbers grow far faster than any repeated addition would give.

## What the base means

A base greater than 1 is growth, and a base between 0 and 1 is decay. A decay of half per period is a base of \(1/2\), and a decay to a tenth is \(1/10\), so the base is the fraction that survives each period rather than the amount lost.

A rate given as a percentage becomes a base of \(1 + r\): growth of 5% per year is a base of 1.05, and decay of 5% per year is 0.95.

## Doubling time and half-life

The time to double solves \(a^t = 2\), so it is \(\log_a 2\), and the half-life is \(\log_a(1/2)\). Neither depends on the starting amount, which is the property that makes them useful: a population's doubling time does not change as the population grows.

## Theorem (the continuous growth model)

Suppose a quantity satisfies $N'(t)=kN(t)$ with $N(0)=N_0$. Then $N(t)=N_0e^{kt}$ for all $t$. Equivalently, if two measurements $(t_1,N_1)$ and $(t_2,N_2)$ with $N_1,N_2>0$ and $t_1\neq t_2$ are given, then $k=\dfrac{1}{t_2-t_1}\ln\dfrac{N_2}{N_1}$.

## Proof

Let $M(t)=N(t)e^{-kt}$. Then $M'(t)=N'(t)e^{-kt}-kN(t)e^{-kt}=e^{-kt}\bigl(N'(t)-kN(t)\bigr)=0$, so $M$ is constant; at $t=0$, $M(0)=N(0)=N_0$. Hence $N(t)e^{-kt}=N_0$, that is $N(t)=N_0e^{kt}$. For the second claim, divide $N_2=N_0e^{kt_2}$ by $N_1=N_0e^{kt_1}$ to get $N_2/N_1=e^{k(t_2-t_1)}$, and take logarithms.

## Worked example

A culture grows from 200 cells to 500 cells in 3 hours. Find $k$ and the doubling time.

**Step 1.** Use $k=\frac{1}{3}\ln\frac{500}{200}=\frac{1}{3}\ln 2.5$.

**Step 2.** Evaluate: $\ln 2.5=0.91629$, so $k=0.30543$ per hour.

**Step 3.** Doubling time solves $e^{kt}=2$, so $t=\ln 2/k=0.69315/0.30543=2.2694$ hours.

**Answer.** $k\approx0.3054$ per hour and the doubling time is about $2.27$ hours.

**Check.** $200e^{0.30543\cdot3}=200e^{0.91629}=200\cdot2.5=500$.

### Common mistake

Fitting $N=N_0+kt$, a straight line. The data double in equal time increments only under an exponential; a linear model would predict 1100 cells at 3 hours from $k=100$ rather than 500.
