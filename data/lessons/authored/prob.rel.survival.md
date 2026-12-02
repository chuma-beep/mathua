# Survival functions

The survival function gives the probability that a lifetime exceeds a given time. It is one minus the distribution function.

## Properties

Survival is non-increasing, starts at one and tends to zero, with the limit equal to the probability of immortality.

## Moments

The mean lifetime is the integral of the survival function over the positive half-line.

## Comparison

Stochastic ordering compares survival functions pointwise, which is stronger than comparing means.

To check your understanding, start at one, integrate survival and compare two curves.

Survival curves encode the whole lifetime law.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the mean is the integral of survival)

Let \(T\ge0\) have survival function \(S(t)=P(T>t)\). Then
\[
E[T]=\int_0^{\infty}S(t)\,dt,
\]
with both sides finite or both infinite.

## Proof

For a nonnegative random variable, Tonelli's theorem applied to the indicator \(\mathbf{1}\{T>t\}\) gives
\[
E[T]=\int_0^\infty P(T>t)\,dt
=\int_0^\infty S(t)\,dt .
\]
Concretely, on the event \(T=\tau\) the integrand \(\mathbf{1}\{t<\tau\}\) integrates to \(\tau\), so integrating over \(t\) first and then over \(\Omega\) reproduces \(E[T]\). The identity is the continuous analogue of the sum formula \(E[N]=\sum_{n\ge0}P(N>n)\) for integer-valued variables.

## Worked example

A Weibull lifetime has survival \(S(t)=e^{-t^{2}}\) for \(t\ge0\). Compute its mean.

By the survival integral,
\[
E[T]=\int_0^{\infty}e^{-t^{2}}\,dt.
\]
Substitute \(u=t^{2}\), so \(dt=du/(2\sqrt{u})\):
\[
E[T]=\frac12\int_0^{\infty}u^{-1/2}e^{-u}\,du
=\frac12\Gamma\left(\tfrac12\right)
=\frac{\sqrt{\pi}}{2}\approx0.8862.
\]

**Answer.** \(E[T]=\sqrt{\pi}/2\approx0.8862\).

**Check.** The Gaussian integral gives \(\int_{-\infty}^{\infty}e^{-t^{2}}dt=\sqrt{\pi}\), and the integrand is even, so the half-line integral is \(\sqrt{\pi}/2\). The median from \(e^{-t^{2}}=1/2\) is \(\sqrt{\ln2}\approx0.8326\), which is below the mean, as expected for a right-skewed lifetime.

### Common mistake

The mean is not the time at which the survival curve crosses one half. That crossing is the median, and here the median \(0.8326\) differs from the mean \(0.8862\). The identity \(E[T]=\int S\) computes the mean, while \(S(t)=1/2\) computes the median.
