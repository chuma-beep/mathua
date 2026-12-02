# Bounds on gradient variance

A variance bound is the number that decides the step size and the convergence rate of a stochastic method. It can come from bounded gradients or from bounded deviation at an optimum.

## Bounded second moment

If the expected squared gradient norm is bounded by a constant, a constant step converges to a neighbourhood whose radius scales with the step and the bound. A decreasing step removes the neighbourhood at the cost of a slower rate.

## Bounded variance at the optimum

A stronger assumption bounds the variance at the solution rather than everywhere. The neighbourhood then shrinks with the step in the same way, but the constant is the variance at the optimum, which is often much smaller.

## The relaxation term

Some analyses use a relaxed bound that grows with the gradient norm. It permits unbounded noise far from the solution and still yields a neighbourhood whose size depends on the noise at the optimum.

To check your understanding, bound the squared norm, bound at the solution and grow with the norm.

Choosing between these bounds is not cosmetic. The step size, the expected rate and the achievable accuracy all follow from which bound the analysis assumes.

## Worked example

Use a variance bound to choose a step for a strongly convex problem with \(\mu=1\), \(L=4\), \(\sigma^2=9\).

**Step 1. Choose the step for convergence.** A constant step below \(1/L=0.25\) keeps the contraction, and \(0.2\) is safe.

**Step 2. Predict the floor.** The stationary error is about \(\eta\sigma^2/(2\mu)=0.2\cdot9/2=0.9\), a root-mean-square of about \(0.95\).

**Step 3. Reduce the floor.** Halving the step to \(0.1\) halves the floor and doubles the time constant.

**Answer.** The bound predicts a floor of about \(0.9\), which matches what a run shows.

**Check.** With \(\sigma^2=1\) the floor falls to \(0.1\), consistent with the linear dependence on variance.

## Theorem

For \(\mu\)-strongly convex, \(L\)-smooth objectives with gradient variance \(\sigma^2\), a constant step \(\eta\le1/L\) gives expected squared error \(O(\eta\sigma^2/\mu)\) at stationarity. The bound is tight up to constants for quadratic problems.

### Common mistake

Using the bound as a guarantee for every run. It is an expectation, and a single trajectory can sit well above it.
