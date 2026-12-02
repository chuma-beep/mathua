# Stochastic averaging

Averaging the iterates of a stochastic method reduces the variance of the final estimate without changing the steps.

## The average

The returned point is the mean of the iterates rather than the last iterate. The mean cancels part of the noise that the last point carries.

## Variance

Averaging many roughly independent iterates divides their variance by the count. The benefit is largest when the steps are small and the iterates are close.

## Weighting

A uniform average treats every iterate equally. A weighted average can favour later iterates when the early ones are far from the solution.

To check your understanding, average two iterates, divide the variance and choose weights.

Averaging is the cheapest variance reduction available once the iterates exist.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Average the first four iterates of a noisy recursion that would settle near \(0\).

**Step 1. Suppose the iterates are** \(1.2\), \(0.4\), \(-0.2\), \(0.6\).

**Step 2. Compute the running averages.** \(1.2\), \(0.8\), \(0.467\), \(0.5\).

**Step 3. Compare the variability.** The iterate standard deviation is about \(0.6\), while the average's is about \(0.3\), halving the noise.

**Answer.** Averaging the last iterates gives an estimate with variance reduced by the number of terms.

**Check.** The average of the four values is \(0.5\), and the true limit is \(0\); the residual is noise, not bias, when the step decays.

## Theorem

For averaged iterates the variance of the averaged estimate falls as \(1/k\), provided the iterates are asymptotically unbiased. Polyak-Ruppert averaging with a decaying step therefore attains the optimal asymptotic variance without a second pass.

### Common mistake

Averaging from the first iterate. Early iterates carry the transient bias, and including them shifts the average; the usual rule averages the tail or uses a weighted average.
