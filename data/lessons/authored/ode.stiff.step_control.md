# Step-size control

A stiff solver chooses its step from an error estimate and a stability constraint at the same time. The controller rejects a step whose estimated error exceeds the tolerance and grows the step only while the estimate stays small.

## The error estimate

An embedded pair computes two approximations of different order from the same stages. Their difference estimates the local error, and the estimate is compared with the tolerance after scaling by the solution size.

## The controller

The new step is the old step times a power of the ratio of tolerance to error. A safety factor keeps the controller from oscillating, and lower and upper bounds prevent a collapse or an enormous jump.

## Stability ceiling

An explicit method also has a maximum stable step set by the fastest mode. A stiff solver removes that ceiling by being stable on the whole left half-plane, so the accuracy estimate alone controls the step.

To check your understanding, compare the embedded pair, apply the power law and identify the fast mode.

Step control is what makes a stiff solver efficient, because the step follows the slow solution rather than the fast transient.

## Theorem (adaptive stepping for stiff problems)

With a stiff solver the step is chosen from the accuracy estimate as $h_{\text{new}}=h(\mathrm{tol}/\mathrm{err})^{1/(p+1)}$ and additionally limited by a stability constraint $h\le\kappa/|\lambda_{\max}|$ when the method is explicit; rejection counts and the observed ratio $h|\lambda|$ are the practical signals that a problem is stiff.

## Proof

Accuracy control is the usual local-error argument. For an explicit method the amplification $|R(h\lambda)|$ exceeds 1 once $h|\lambda|$ leaves the stability region, so stability imposes a ceiling independent of accuracy; that ceiling is what makes explicit methods useless on stiff problems, since $\kappa/|\lambda_{\max}|$ may be orders of magnitude below the accuracy-limited step. A rising rejection rate at a step the accuracy estimate would allow is therefore evidence of stiffness, not of a bad error estimator.

## Worked example

Take $\lambda_{\max}=-10^{4}$ and an explicit method with stability interval $[-2.78,0]$.

**Step 1.** Stability allows $h\le2.78/10^{4}=2.78\times10^{-4}$.

**Step 2.** Accuracy at tolerance $10^{-6}$ would allow $h\approx10^{-2}$.

**Step 3.** So the step is forced $36$ times smaller than accuracy needs, and a stiff solver would remove that restriction.

**Answer.** $h\approx2.8\times10^{-4}$, set by stability rather than accuracy.

**Check.** At that step $|h\lambda|=2.78$ sits at the RK4 boundary, so a slightly larger step diverges.

### Common mistake

Blaming the error estimator when steps are rejected repeatedly on a stiff problem. The cause is the stability ceiling, and the fix is a different method, not a smaller tolerance.
