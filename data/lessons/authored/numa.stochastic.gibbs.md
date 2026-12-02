# Gibbs sampling

Gibbs sampling updates one coordinate at a time from its full conditional distribution. Every proposal is accepted, so no acceptance ratio is needed.

## The sweep

One sweep replaces each coordinate in turn with a draw from its conditional given the others. The stationary distribution of the chain is the joint target.

## Relation to Metropolis

A full conditional draw is a Metropolis step with acceptance probability one. Gibbs is therefore a special case with a particular proposal.

## Limitations

Strong dependence between coordinates makes the chain move slowly. Reparametrisation or blocking restores mixing.

To check your understanding, draw each coordinate, set the acceptance to one and spot dependent coordinates.

Gibbs sampling is Metropolis where the proposal is the exact conditional.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Gibbs sampling updates each coordinate from its full conditional)

For a target $\pi(x_1,\dots,x_d)$, replacing coordinate $j$ by a draw from $\pi(x_j\mid x_{-j})$ leaves $\pi$ invariant, and the chain is a special case of Metropolis-Hastings with acceptance probability one.

## Proof

The Gibbs kernel is a composition of coordinate-wise kernels, each of which satisfies detailed balance with respect to $\pi$ because the conditional is proportional to the joint on the slice where the other coordinates are fixed. A composition of kernels each preserving $\pi$ preserves $\pi$, so the sweep leaves the target invariant; the acceptance is one because the proposal is exactly the conditional.

## Worked example

**Step 1.** Target a bivariate normal with unit variances and correlation $\rho=0.8$.
**Step 2.** The conditional of $x_1$ given $x_2$ is $N(0.8x_2,\,1-0.64)=N(0.8x_2,0.36)$.
**Step 3.** From $(0,0)$: draw $x_1\sim N(0,0.36)$ giving $-0.2$, then $x_2\sim N(0.8(-0.2),0.36)=N(-0.16,0.36)$ giving $0.1$.

**Answer.** one sweep gives $(-0.2,\,0.1)$, moving toward the correlated ridge.

**Check.** Repeating, the chain's covariance converges to the target with off-diagonal $0.8$, which is what the conditional means encode.

### Common mistake

updating coordinates from conditionals that are not the full conditionals, such as conditioning on only some of the other coordinates; the invariant distribution is then wrong.
