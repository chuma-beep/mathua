# Standard Error of a Proportion

**Standard error of a proportion:** For a sample proportion $\hat{p}$ from $n$ independent trials, $\mathrm{SE} = \sqrt{\hat{p}(1 - \hat{p})/n}$. It estimates the standard deviation of the sampling distribution of $\hat{p}$.

## The variability of a proportion

A proportion is a mean of zeros and ones, so its standard error follows the same pattern as the mean's: variability shrinks as the square root of the sample size. The factor $\hat{p}(1-\hat{p})$ is largest at 0.5, so a poll near a tied race is the most uncertain.

## Worked: a poll of 400

1. A poll of 400 gives $\hat{p} = 0.5$.
2. Then $\hat{p}(1-\hat{p})/n = 0.25/400 = 0.000625$.
3. The standard error is $\sqrt{0.000625} = 0.025$, or 2.5 percentage points.

## From standard error to margin

A 95 percent interval is roughly $\hat{p} \pm 1.96\,\mathrm{SE}$, so the poll above has a margin of about 4.9 percentage points. The interval is wider for smaller samples and for proportions near 0.5. Its accuracy also assumes independent, randomly selected respondents, which is often the harder assumption to defend.

## Worked example

A sample of 250 respondents contains 90 who support a policy. Compute the sample proportion, its standard error and the 95 percent margin of error.

1. The sample proportion is
\[
\hat{p}=\frac{90}{250}=0.36.
\]
2. The standard error is
\[
SE=\sqrt{\frac{0.36\cdot0.64}{250}}=\sqrt{\frac{0.2304}{250}}\approx\sqrt{0.0009216}\approx0.03036.
\]
3. The 95 percent margin is \(1.96\cdot0.03036\approx0.0595\), about 6 percentage points.
4. The interval runs from about 0.3005 to 0.4195.

## Derivation

The sample proportion is the mean of \(n\) independent Bernoulli variables with success probability \(p\). Each has variance \(p(1-p)\), so
\[
\operatorname{Var}(\hat{p})=\frac{p(1-p)}{n},
\qquad
SE(\hat{p})=\sqrt{\frac{p(1-p)}{n}}.
\]
Replacing the unknown \(p\) by \(\hat{p}\) gives the estimated standard error. The function \(p(1-p)\) is a downward parabola with maximum \(1/4\) at \(p=1/2\), so the standard error is largest near a tied race and smaller near the extremes. This is why a poll near 50 percent needs the largest sample for a given margin. The normal approximation to the sampling distribution follows from the central limit theorem and is adequate when \(n\hat{p}\) and \(n(1-\hat{p})\) are both at least about ten.
