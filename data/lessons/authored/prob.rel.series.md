# Series systems

A series system works only when every component works, so its reliability is the product of the component reliabilities.

## Reliability

With independent components, series reliability is the product \(R_1\cdots R_n\).

## Hazard

Hazards add in series, because the log reliability is a sum of log reliabilities.

## Weakest link

The system is no more reliable than its least reliable component, so a long series degrades quickly.

To check your understanding, multiply the components, take logs and find the smallest factor.

Series systems multiply reliability and add hazard.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (hazards add in series)

For \(n\) independent components in series, with survival functions \(S_i\) and hazards \(h_i\), the system survival and hazard are
\[
S_{\text{sys}}(t)=\prod_{i=1}^{n}S_i(t),
\qquad
h_{\text{sys}}(t)=\sum_{i=1}^{n}h_i(t).
\]
In particular, for independent exponential components with rates \(\lambda_i\), the system lifetime is exponential with rate \(\sum_i\lambda_i\).

## Proof

A series system works only when every component works, so under independence
\[
S_{\text{sys}}(t)=P(T_1>t,\dots,T_n>t)=\prod_{i=1}^{n}S_i(t).
\]
Taking logarithms,
\[
\log S_{\text{sys}}(t)=\sum_{i=1}^{n}\log S_i(t).
\]
Differentiating and using \(h_i=-(\log S_i)^{\prime}\),
\[
h_{\text{sys}}(t)=-\frac{d}{dt}\log S_{\text{sys}}(t)
=\sum_{i=1}^{n}h_i(t).
\]
For exponential components \(h_i=\lambda_i\), so the sum is constant and the system lifetime is exponential with that total rate.

## Worked example

Two independent components in series have exponential lifetimes with rates \(\lambda_1=0.02\) and \(\lambda_2=0.03\) per hour. Find the system hazard, the system mean lifetime and the reliability at \(10\) hours.

The hazards add:
\[
h_{\text{sys}}=0.02+0.03=0.05\ \text{per hour}.
\]
The system lifetime is exponential with rate \(0.05\), so
\[
E[T_{\text{sys}}]=\frac{1}{0.05}=20\ \text{hours},
\qquad
R_{\text{sys}}(10)=e^{-0.05\cdot10}=e^{-0.5}\approx0.6065.
\]

**Answer.** \(h_{\text{sys}}=0.05\) per hour, mean lifetime \(20\) hours, \(R_{\text{sys}}(10)\approx0.6065\).

**Check.** The product form gives \(e^{-0.2}e^{-0.3}=e^{-0.5}=0.6065\), matching the sum of hazards. The mean \(20\) hours is less than either component mean of \(50\) and \(33.3\) hours, as a series system must be. The reciprocal of the summed rate equals the mean lifetime because the lifetime is exponential.

### Common mistake

The mean lifetime of a series system is not the minimum, the product or the average of the component means. With exponential components it is the reciprocal of the summed rates, here \(20\) hours. The identity \(h_{\text{sys}}=\sum h_i\) also does not require exponential lifetimes; only the exponential special case uses constant rates.
