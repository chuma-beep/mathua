# Radial basis function kernels

The radial basis function kernel depends only on the distance between points. A length scale sets how quickly similarity decays, and the kernel is positive definite for every positive scale.

## The formula

The kernel is \(\exp(-\gamma\|x-y\|^2)\) for a positive \(\gamma\). At zero distance its value is one.

## The length scale

Writing \(\gamma=1/(2\sigma^2)\) makes \(\sigma\) the length scale. Doubling \(\sigma\) makes distant points more similar.

## The feature space

The kernel expands into an infinite-dimensional feature space. That expansion is why a finite data set can still be separated by a smooth boundary.

To check your understanding, evaluate at zero distance, convert gamma to sigma and name the dimension.

The RBF kernel measures similarity with a Gaussian bump around each point.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the RBF kernel is infinite-dimensional)

$k(x,y)=\exp(-\gamma\|x-y\|^2)$ is positive definite for every $\gamma>0$ and corresponds to an infinite-dimensional feature space; its expansion follows from $e^{2\gamma x\cdot y}=e^{\gamma\|x\|^2}e^{\gamma\|y\|^2}\sum_m\frac{(2\gamma)^m}{m!}(x\cdot y)^m$, a sum of polynomial kernels.

## Proof

Each polynomial kernel $(\gamma x\cdot y)^m/m!$ is positive semidefinite, and a sum of PSD kernels is PSD with nonnegative coefficients. Since every degree appears, the feature space is infinite-dimensional, and the Gaussian factor $e^{-\gamma\|x\|^2}e^{-\gamma\|y\|^2}$ rescales each point without changing the inner product structure.

## Worked example

**Step 1.** $\gamma=1$, $\|x-y\|^2=2$.
**Step 2.** $k=e^{-2}=0.1353$.
**Step 3.** With $\gamma=0.1$ the same distance gives $e^{-0.2}=0.8187$.

**Answer.** $0.1353$ at $\gamma=1$ and $0.8187$ at $\gamma=0.1$.

**Check.** The length scale is $1/\sqrt{2\gamma}$: $0.707$ at $\gamma=1$ and $2.24$ at $\gamma=0.1$, so the smaller $\gamma$ gives a smoother, longer-range kernel.

### Common mistake

choosing $\gamma$ before standardising the features; the effective length scale is then in the units of whichever feature has the largest variance.
