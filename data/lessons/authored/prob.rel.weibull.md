# The Weibull distribution

The Weibull distribution is the standard lifetime family with a shape parameter that controls the hazard's trend.

## Survival

Survival is the exponential of minus \((t/\lambda)^k\), with scale \(\lambda\) and shape \(k\).

## Hazard

The hazard is proportional to \(t^{k-1}\), so it decreases for \(k<1\), stays constant at \(k=1\) and increases for \(k>1\).

## Special case

Shape one is the exponential distribution, the memoryless member of the family.

To check your understanding, scale the time, differentiate the log survival and set shape to one.

The Weibull shape parameter chooses the ageing story.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Weibull hazard and its shape)

The Weibull survival function with scale \(\lambda>0\) and shape \(k>0\) is
\[
S(t)=\exp\left(-\left(\frac{t}{\lambda}\right)^{k}\right),\qquad t\ge0,
\]
and its hazard is
\[
h(t)=\frac{k}{\lambda}\left(\frac{t}{\lambda}\right)^{k-1}.
\]
The hazard decreases for \(k<1\), is constant for \(k=1\) and increases for \(k>1\). The law is exponential exactly when \(k=1\).

## Proof

Differentiate the log survival:
\[
\log S(t)=-\left(\frac{t}{\lambda}\right)^{k},
\qquad
h(t)=-\frac{d}{dt}\log S(t)
=\frac{k}{\lambda}\left(\frac{t}{\lambda}\right)^{k-1}.
\]
The factor \(t^{k-1}\) decreases for \(k<1\), is constant for \(k=1\) and increases for \(k>1\), and the positive constants do not change that trend. If \(k=1\), then \(h=1/\lambda\) is constant and \(S(t)=e^{-t/\lambda}\), the exponential law. Conversely, a constant hazard forces \(k-1=0\), so \(k=1\).

## Worked example

A bearing lifetime is Weibull with scale \(\lambda=1000\) hours and shape \(k=2\). Find the hazard at \(1000\) hours, the survival at \(1000\) hours and the median lifetime.

At \(t=\lambda\),
\[
h(1000)=\frac{2}{1000}\left(1\right)^{1}=0.002\ \text{per hour},
\qquad
S(1000)=e^{-1}\approx0.3679.
\]
The median solves \(e^{-(t/1000)^{2}}=1/2\):
\[
t=1000\sqrt{\ln2}\approx832.6\ \text{hours}.
\]

**Answer.** \(h(1000)=0.002\) per hour, \(S(1000)=e^{-1}\approx0.3679\), median \(\approx832.6\) hours.

**Check.** The mean is \(\lambda\Gamma(1+1/k)=1000\,\Gamma(1.5)=1000(\sqrt{\pi}/2)\approx886.2\) hours, above the median because the law is right-skewed. The hazard is increasing because \(k=2>1\), consistent with wear-out. At the scale parameter the survival is always \(e^{-1}\), whatever the shape.

### Common mistake

A shape above one does not make the mean exceed the scale. For \(k>1\), \(\Gamma(1+1/k)<1\), so the mean \(\lambda\Gamma(1+1/k)\) is below \(\lambda\); here \(886.2<1000\). The scale is not the mean except in the exponential case \(k=1\), where \(\Gamma(2)=1\).
