# The z-score

## Standard deviations from the mean

A z-score says how many standard deviations a value lies from the mean, and in which direction. It is the difference from the mean divided by the standard deviation, so a value one standard deviation above the mean has a z-score of one.

The division is what makes values from different distributions comparable: a height and a test score have nothing in common until both are expressed in their own standard deviations.

## Standardising

Subtracting the mean and dividing by the standard deviation turns any distribution into one with mean zero and standard deviation one, and that operation is called standardising. Every z-score is a value of the standardised version of its own data.

The standard normal table is exactly the table of z-scores, which is why the transformation is the first step of any normal-probability question.

## What the sign and size mean

A positive z-score is above the mean and a negative one below, and the magnitude says how unusual the value is. In a roughly normal distribution, about two thirds of the values have z-scores between minus one and one, and almost all are within three.

That is why a z-score of three is worth commenting on and a z-score of a half is not, regardless of the units the original measurement was in.

## Worked example

A test has mean $70$ and standard deviation $8$. A score of $86$ has

$$z = \frac{86 - 70}{8} = 2,$$

and a score of $62$ has $z = (62-70)/8 = -1$. The first is two standard deviations above the mean, the second one below.

Now compare a height of $185$ cm in a group with mean $170$ cm and standard deviation $10$ cm with a score of $86$ on the test. The height has $z = 1.5$, the score has $z = 2$. The score is the more unusual value relative to its own group, even though $185$ is a larger number than $86$. Standardising removes the units and the scale, which is the whole point.

## Derivation

Let $X$ have mean $\mu$ and standard deviation $\sigma > 0$, and set

$$Z = \frac{X - \mu}{\sigma}.$$

Linearity of expectation gives

$$E[Z] = \frac{E[X] - \mu}{\sigma} = 0,$$

and the variance scales by the square of the factor:

$$\operatorname{Var}(Z) = \frac{\operatorname{Var}(X)}{\sigma^2} = 1.$$

So standardising always produces mean zero and variance one, whatever the original location and scale. The operation is affine, so it preserves the shape of the distribution: a normal becomes standard normal, a skewed distribution stays skewed with the same skewness.

For a normal variable, the standardised value can be looked up in the standard normal table, which is why the transformation is the first step of a normal-probability calculation. For any variable with finite variance, Chebyshev's inequality bounds the tails: $P(|Z| \ge k) \le 1/k^2$. That bound is loose, but it needs no shape assumption, and it makes the same point: the size of a z-score measures distance in units that are comparable across distributions.
