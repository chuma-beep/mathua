# Metropolis-Hastings

Metropolis-Hastings builds a Markov chain whose stationary distribution is the target. A proposal is accepted with a probability that corrects for the proposal's asymmetry.

## Acceptance

Accept with probability \(\min(1,\pi(y)q(x\mid y)/\pi(x)q(y\mid x))\). A symmetric proposal cancels the ratio of proposal densities.

## Detailed balance

The acceptance rule is chosen so that the chain satisfies detailed balance. That condition makes the target stationary without knowing its normalising constant.

## Tuning

A proposal that is too small accepts almost everything but moves slowly. A proposal that is too large is rejected constantly; an acceptance rate near one quarter is a common target in high dimension.

To check your understanding, form the target ratio, state detailed balance and diagnose slow mixing.

The acceptance ratio is what turns an arbitrary proposal into the target distribution.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Metropolis-Hastings accepts with the likelihood ratio)

Proposing $Y$ from $q(\cdot\mid x)$ and accepting with probability $\min\{1,\frac{\pi(Y)q(x\mid Y)}{\pi(x)q(Y\mid x)}\}$ leaves the target $\pi$ invariant; for a symmetric proposal the ratio reduces to $\pi(Y)/\pi(x)$.

## Proof

The transition kernel is $P(x,dy)=q(y\mid x)\alpha(x,y)dy$ plus a point mass at $x$ for rejection. Detailed balance requires $\pi(x)q(y\mid x)\alpha(x,y)=\pi(y)q(x\mid y)\alpha(y,x)$, and the stated acceptance probability satisfies it: if $\pi(y)q(x\mid y)>\pi(x)q(y\mid x)$ then $\alpha(x,y)=1$ and $\alpha(y,x)$ is the reciprocal ratio, making both sides equal. A kernel satisfying detailed balance leaves $\pi$ invariant.

## Worked example

**Step 1.** Target $N(0,1)$, proposal $Y=x+Z$ with $Z\sim N(0,0.5^2)$, current $x=0$, proposed $y=0.7$.
**Step 2.** The ratio is $\pi(0.7)/\pi(0)=\exp(-0.245)=0.7827$, and the proposal is symmetric.
**Step 3.** Accept with probability $0.7827$; if $y=-0.4$ the ratio is $0.9231$.

**Answer.** accept $y=0.7$ with probability $0.7827$.

**Check.** The chain's stationary distribution is $N(0,1)$ by detailed balance, so the empirical histogram converges to the target whatever the start.

### Common mistake

using an asymmetric proposal with the symmetric acceptance ratio; the chain then has the wrong stationary distribution and the bias does not vanish as $N$ grows.
