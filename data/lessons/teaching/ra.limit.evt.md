# The Extreme Value Theorem

**Extreme value theorem:** a continuous function on a closed bounded interval attains a maximum and a minimum, so there are points of the interval where the function takes its largest and smallest values.

## The statement

A function continuous on a closed bounded interval has a maximum value and a minimum value that are actually attained at points of the interval. Both hypotheses are needed: the interval must be closed so the endpoints are included and bounded so the values cannot run away. The theorem turns a bound on the values into the existence of a place where the bound is reached, which is exactly what optimisation and many existence proofs require.

## Why the hypotheses matter

Drop either hypothesis and the conclusion fails. The function one over x is continuous on the half-open interval from nought to one but is unbounded there, so it has no maximum. The same function is continuous on the open interval from nought to one but again unbounded. On the whole line the identity function is continuous and bounded below but has no maximum. Each example removes exactly one hypothesis and loses exactly one part of the conclusion, which is the sharpest way to see why both are stated.

## Consequences

The theorem says the continuous image of a closed bounded interval is again a closed bounded interval, so it is bounded and attains its endpoints. It is the existence half of every maximum-minimum optimisation: the candidates found by calculus are compared knowing that a largest value exists. Together with the intermediate value theorem it shows that a continuous function on a closed bounded interval takes every value between its attained minimum and maximum, so the image is exactly that interval.

## Theorem (Extreme value theorem)

A continuous function $f : K \to \mathbb{R}$ on a nonempty compact metric space attains its maximum and minimum.

## Proof

The image $f(K)$ is compact, hence closed and bounded, so $\sup f(K)$ and $\inf f(K)$ are finite. Since $f(K)$ is closed it contains its supremum: take $y_n \in f(K)$ with $y_n \to \sup f(K)$; closedness places the limit in $f(K)$, so some $x$ has $f(x) = \sup f(K)$. The same argument gives the minimum.

## Worked example

Find the extrema of $f(x) = x^3 - 3x$ on $[-2,2]$.

**Step 1.** $f$ is continuous and $[-2,2]$ is compact, so both extrema are attained.

**Step 2.** $f'(x) = 3x^2 - 3$ vanishes at $x = \pm1$.

**Step 3.** Evaluate $f(-2) = -2$, $f(-1) = 2$, $f(1) = -2$, $f(2) = 2$.

**Answer.** The maximum is $2$, attained at $x = -1$ and $x = 2$; the minimum is $-2$, attained at $x = -2$ and $x = 1$.

**Check.** The critical values and the endpoint values together cover all candidates, and the largest is $2$, consistent with the theorem promising attainment.

### Counterexample

Compactness of the domain is essential. On $(0,1)$ the continuous function $f(x) = x$ has no maximum and no minimum, and $f(x) = 1/x$ is unbounded above. The image of a non-compact set need not be closed, so the supremum can sit outside the image, and no point of the domain realises it.
