# The Central Limit Theorem by Characteristic Functions

**Central limit theorem by characteristic functions:** the transform of a standardised sum converges to the exponential of minus half the square, the transform of the standard normal.

## Expanding the log transform

Near the origin the logarithm of the transform of a single standardised summand is minus half the square of the parameter over the index, plus a remainder that vanishes faster. The expansion uses only the first two moments, which is why the limit depends on the summands only through their mean and variance. Independence is not even needed for the expansion step.

## Multiplying and taking the limit

Because the summands are independent, the transform of the sum is the product of the individual transforms, and taking logarithms turns that product into a sum. The sum of the quadratic terms accumulates to minus half the square, while the remainders vanish. Exponentiation returns the transform of the standard normal.

## Identifying the limit law

The limit transform is continuous at zero and is recognised as that of the standard normal. The continuity theorem then converts this pointwise convergence of transforms into weak convergence of the standardised sums. The whole proof is an analytic computation followed by a single probabilistic theorem.

## Theorem (the central limit theorem)

Let $X_1,X_2,\dots$ be independent and identically distributed with mean $\mu$ and finite variance $\sigma^2>0$, and let $S_n=X_1+\cdots+X_n$. Then
$$\frac{S_n-n\mu}{\sigma\sqrt n}\Longrightarrow N(0,1),$$
that is, the standardised sums converge in distribution to the standard normal.

## Proof

Write $Y_i=(X_i-\mu)/\sigma$, so the $Y_i$ are standardised with mean zero and variance one, and let $\varphi$ be their characteristic function. Near zero, Taylor expansion with a remainder gives
$$\log\varphi(t)=-\frac{t^2}{2}+o(t^2),$$
because the first derivative at zero is $iE[Y]=0$ and the second is $-E[Y^2]=-1$. Independence makes the transform of $n^{-1/2}\sum Y_i$ equal to $\varphi(t/\sqrt n)^n$, so its logarithm is
$$n\log\varphi\!\left(\frac{t}{\sqrt n}\right)=n\left(-\frac{t^2}{2n}+o\!\left(\frac1n\right)\right)\to-\frac{t^2}{2}.$$
Exponentiating gives $e^{-t^2/2}$, the transform of the standard normal, and the continuity theorem converts transform convergence into convergence in distribution.

## Worked example

A fair coin is tossed 100 times. Estimate $P(S_{100}\le45)$ by the normal approximation.

**Step 1.** $\mu=0.5$, $\sigma^2=0.25$, so $E[S_{100}]=50$ and $\operatorname{sd}(S_{100})=\sqrt{25}=5$.

**Step 2.** Apply the continuity correction: $P(S_{100}\le45)\approx P(Z\le(45.5-50)/5)=P(Z\le-0.9)$.

**Step 3.** $\Phi(-0.9)=0.1841$.

**Answer.** $P(S_{100}\le45)\approx0.1841$.

**Check.** The exact binomial probability is $0.1841$ to four places, so the approximation is accurate at $n=100$; without the correction the estimate would be $\Phi(-1)=0.1587$, which is further from the truth.

### Common mistake

applying the theorem to variables with infinite variance or to a fixed small $n$ without checking the skew. The conclusion needs $\sigma^2<\infty$, and at small $n$ a skewed summand, such as a Bernoulli with $p=0.05$, needs a much larger sample before the normal shape appears.
