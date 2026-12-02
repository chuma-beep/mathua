# Certified robustness

Certified robustness proves that no perturbation inside a region changes a prediction. The certificate is a radius, and it holds for every input in that radius.

## The margin bound

A classifier with margin \(m\) and Lipschitz constant \(L\) is certified within \(m/L\). A larger margin or a smaller constant widens the certificate.

## Randomised smoothing

Gaussian smoothing certifies a radius from the probability of the top class. More samples tighten the estimate of that probability.

## The cost

Certification is usually done per input. A test set of \(n\) inputs needs \(n\) certificates, each with its own optimisation or sampling.

To check your understanding, read the margin, sample the noise and certify one input.

A certificate replaces an empirical attack with a proof over a region.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (randomized smoothing certifies a radius)

If a classifier $f$ smoothed by Gaussian noise of scale $\sigma$ predicts class $c$ with probability $p_1\ge p_2\ge\cdots$ on the smoothed distribution, then the prediction is certifiably unchanged for every perturbation of $\ell_2$ norm at most
$$R=\frac{\sigma}{2}\bigl(\Phi^{-1}(p_1)-\Phi^{-1}(p_2)\bigr).$$

## Proof

The argument is a Neyman-Pearson bound: a perturbation that changes the most likely class must shift enough probability mass between the top two classes, and the Gaussian likelihood ratio between two centres separated by distance $d$ is bounded by $e^{d^2/(2\sigma^2)}$ in each direction. Combining the shift needed with that bound and inverting the normal CDF gives the radius.

## Worked example

**Step 1.** $\sigma=0.5$, $p_1=0.9$, $p_2=0.05$.
**Step 2.** $\Phi^{-1}(0.9)=1.2816$, $\Phi^{-1}(0.05)=-1.6449$.
**Step 3.** $R=0.25(1.2816+1.6449)=0.7316$.

**Answer.** certified radius $0.73$ in $\ell_2$.

**Check.** At $p_1=0.99$ the radius grows to $0.25(2.326+1.645)=0.993$, so a more confident smoothed classifier certifies further.

### Common mistake

certifying with a radius larger than the smoothing scale $\sigma$; the bound is only meaningful relative to the noise level, and accuracy falls as $\sigma$ grows.
