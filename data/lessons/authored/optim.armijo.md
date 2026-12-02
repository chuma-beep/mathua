# The Armijo condition

The Armijo condition accepts a step only when the objective decreases by at least a fixed fraction of what the first-order model predicts. It prevents a line search from accepting a step that is technically downhill but barely so, and it is the sufficient-decrease half of the Wolfe conditions.

## Testing sufficient decrease

Compute the predicted decrease as the step size times the inner product of the gradient with the direction. The condition compares the actual decrease with a fraction, usually small, of that prediction. If the actual decrease is at least the fraction, the step passes. The test needs two evaluations per trial: the current point and the trial point.

## Choosing a backtracking step

Start with a trial size and shrink it by a fixed factor until the condition holds. Each shrink costs one evaluation. The number of shrinks is usually small near a good direction and larger when the direction is poor. The final accepted size is what the method uses for the update.

## Comparing two trial steps

Two trial sizes can be compared by their predicted and actual decreases. The larger size that still satisfies the condition is generally preferred, because it makes more progress. A size that fails the condition is rejected regardless of how large its predicted decrease was.

Sufficient decrease is the cheapest safeguard against a useless step. It is one inequality, it needs no second derivative, and it is the part of a line search that guarantees the objective sequence decreases.

## Worked example

Test \(\alpha=1\) and then \(\alpha=0.5\) for \(f(x)=x^2\) at \(x=2\) with direction \(p=-4\) and \(c_1=0.1\).

**Step 1. The sufficient decrease target.** Here \(f(2)=4\) and \(g^\top p=4\cdot(-4)=-16\). The Armijo bound is \(4+0.1\,\alpha\,(-16)\), which is \(2.4\) at \(\alpha=1\) and \(3.2\) at \(\alpha=0.5\).

**Step 2. Trial at \(\alpha=1\).** \(x+p=-2\) and \(f(-2)=4\), which is not below \(2.4\). Reject.

**Step 3. Trial at \(\alpha=0.5\).** \(x+0.5p=0\) and \(f(0)=0\), which is below \(3.2\). Accept.

**Answer.** The step length \(0.5\) is accepted; the full step is rejected because the objective did not fall by the required fraction of the predicted fall.

**Check.** The accepted decrease is \(4\), comfortably above the required \(0.8\).

## Derivation

Taylor's theorem gives \(f(x+\alpha p)=f(x)+\alpha g^\top p+O(\alpha^2)\). For small \(\alpha\) the first-order term dominates, so any \(c_1\in(0,1)\) eventually accepts. The condition compares the actual decrease with a fixed fraction \(c_1\) of the predicted one.

### Common mistake

Choosing \(c_1\) close to one. The condition then demands nearly the whole predicted decrease, the search shrinks to a tiny step and progress stalls.
