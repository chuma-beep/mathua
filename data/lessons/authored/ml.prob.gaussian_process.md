# Gaussian process priors

A Gaussian process places a joint Gaussian distribution over function values at every finite set of inputs. The kernel fixes the covariance, so conditioning on observations gives a posterior over functions rather than a single fit.

## The covariance matrix

With \(n\) observed inputs the covariance matrix has \(n^2\) entries. Symmetry leaves \(n(n+1)/2\) independent entries before noise is added.

## Posterior prediction

The posterior mean at a new input is a weighted combination of the observed values. The weights come from the kernel between the new input and each observation.

## The noise term

Adding noise variance \(\sigma^2\) to the diagonal makes the matrix positive definite. Without that term the matrix can be singular when two inputs coincide.

To check your understanding, count the covariance entries, count the weights and add the diagonal term.

A Gaussian process is a prior over functions, and conditioning is the update.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a Gaussian process is a distribution over functions)

A Gaussian process is a collection of random variables, any finite number of which are jointly Gaussian, specified by a mean function $m$ and a kernel $k$; the kernel must be positive semidefinite, and it encodes smoothness, length scale and periodicity.

## Proof

Consistency of the finite-dimensional marginals is guaranteed by the Kolmogorov extension theorem once the covariance matrices are PSD and compatible under restriction, which the kernel property ensures. Smoothness of the sample paths follows from the smoothness of the kernel: the RBF kernel gives infinitely differentiable paths, the Ornstein-Uhlenbeck kernel gives continuous but non-differentiable ones.

## Worked example

**Step 1.** RBF kernel with length scale $\ell=1$; samples at $x=0$ and $x=1$.
**Step 2.** The covariance matrix is $\begin{pmatrix}1&0.6065\\0.6065&1\end{pmatrix}$.
**Step 3.** A draw has correlation $0.6065$ between the two points.

**Answer.** correlation $0.6065$ at unit separation.

**Check.** The eigenvalues $1.6065$ and $0.3935$ are positive, confirming the covariance is PSD.

### Common mistake

using a kernel with a negative eigenvalue, such as a squared distance; the "covariance" matrix is then not a covariance and sampling fails.
