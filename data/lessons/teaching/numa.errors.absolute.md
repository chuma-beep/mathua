# Absolute and Relative Error

**Error:** the absolute error is the size of the difference between an approximation and the true value, and the relative error divides it by the size of the true value.

## Two measures of error

The absolute error is $|\hat{x} - x|$, the plain distance between the approximation and the truth. The relative error is that distance divided by $|x|$, the true value, which removes the units and makes the number comparable across scales. A kilometre of absolute error is huge when measuring a computer chip and small when measuring a planet, so the relative error is usually the one that matters.

## Worked: a rounded measurement

A quantity with true value one thousand is approximated by nine hundred ninety nine. The absolute error is one, and the relative error is one divided by a thousand, which is 0.001. Approximating five hundred by five hundred and five gives an absolute error of five and a relative error of five over five hundred, which is 0.01, ten times larger than the first.

## Why relative error is the default

Rounding to a fixed number of significant digits keeps the relative error bounded and lets the absolute error grow with the size of the number. Numerical analysis therefore measures accuracy in relative terms almost everywhere. An algorithm is judged good when its relative error stays close to the unit roundoff, not when its absolute error is small in some fixed unit.

## Theorem (absolute and relative error)

For an approximation $\hat x$ to a true value $x\neq0$, the absolute error is $|x-\hat x|$ and the relative error is $|x-\hat x|/|x|$. A bound on the relative error is what makes accuracy scale-free.

## Proof

Both quantities are nonnegative by construction and vanish exactly when $\hat x=x$. The relative error is the absolute error measured in units of $|x|$, so multiplying the data by a constant leaves it unchanged while the absolute error scales; that invariance is why algorithm analysis quotes relative bounds.

## Worked example

Approximate $\sqrt2$ by $1.414$.
**Step 1.** $\sqrt2=1.41421356\ldots$, so the absolute error is $2.1356\times10^{-4}$.
**Step 2.** Divide by $1.41421356$: relative error $1.510\times10^{-4}$.
**Step 3.** Approximating $200\sqrt2$ by $282.8$ gives absolute error $0.0427$ but the same relative error.

**Answer.** absolute $2.14	imes10^{-4}$, relative $1.51	imes10^{-4}$.

**Check.** $1.414(1+1.510\times10^{-4})=1.41421$, consistent with the exact value.

### Common mistake

Reporting absolute error for data of wildly different sizes; $0.001$ is excellent for $10^{6}$ and catastrophic for $10^{-6}$.
