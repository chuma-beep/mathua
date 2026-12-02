# The trust-region ratio

A trust-region method builds a quadratic model, restricts the step to a ball and then compares the predicted decrease with the actual decrease. That ratio decides whether the step is accepted and whether the radius grows, shrinks or stays. The ratio is the feedback signal that keeps the model honest.

## Computing the ratio

The numerator is the actual decrease in the objective from the current point to the trial point. The denominator is the decrease predicted by the quadratic model over the same step. The ratio is the first divided by the second. A ratio near one means the model is accurate, a ratio near zero or negative means it is not.

## Accepting or rejecting a step

A common rule accepts the step when the ratio exceeds a small threshold and rejects it otherwise. A rejected step leaves the point unchanged and reduces the radius. Acceptance does not require a ratio of one, only enough agreement that progress is real.

## Updating the radius

A high ratio expands the radius, a moderate ratio keeps it and a low ratio contracts it. The thresholds and factors are parameters, and the logic is the same in every implementation. The sequence of radii records how much the model has earned the right to be trusted.

The ratio turns a model into a controlled step. It is why trust-region methods are robust when curvature changes quickly and why their parameters have a clear meaning.

## Worked example

Compute the trust-region ratio for \(f(x)=x^2\) at \(x=1\) with the model \(m(p)=1+2p+p^2\) and step \(p=-1\).

**Step 1. Actual decrease.** \(f(1)-f(0)=1-0=1\).

**Step 2. Predicted decrease.** \(m(0)-m(-1)=1-(1-2+1)=1\).

**Step 3. Ratio.** \(\rho=1/1=1\), so the model predicted the decrease exactly.

**Answer.** With the usual thresholds the step is accepted and, since \(\rho>0.75\), the radius is enlarged.

**Check.** Take \(p=+1\) instead: the actual change is \(f(2)-f(1)=3\), but the model predicts \(m(0)-m(1)=1-(1+2+1)=-3\), a ratio of \(-1\). The step is rejected and the radius shrinks.

## Theorem

If the model is a second-order Taylor expansion, the ratio tends to \(1\) as the step tends to zero. A ratio near one therefore certifies that the model is trustworthy at that scale, which is the evidence the radius update acts on.

### Common mistake

Enlarging the radius on a large ratio caused by a lucky step in a bad model. The ratio measures agreement with the model, not the size of the decrease, so it is trusted only together with a step that actually met the model.
