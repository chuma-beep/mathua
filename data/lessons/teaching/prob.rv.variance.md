# Variance by the Second Moment

**Variance:** $\operatorname{Var}(X) = E[(X - \mu)^2] = E[X^2] - \mu^2$, where $\mu = E[X]$.

## Spread about the mean

Variance averages the squared distance from the mean, so it measures spread rather than location. Expanding the square and using linearity gives the computational form $E[X^2] - \mu^2$, which needs only the first two moments and avoids subtracting from every value. Squaring makes large deviations count disproportionately and keeps the two sides from cancelling.

## Worked: a three-point pmf

A variable takes zero, one and two with probabilities one quarter, one half and one quarter. The mean is one, and the second moment is $0 + 0.5 + 1 = 1.5$, so the variance is $1.5 - 1 = 0.5$. The same numbers from the definition give $0.25(1)^2 + 0.5(0)^2 + 0.25(1)^2 = 0.5$, which checks the two forms agree.

## Scaling and units

Variance is in squared units of the variable, so its square root, the standard deviation, is the quantity to compare with the values themselves. Shifting a variable does not change its variance, while scaling it by a constant multiplies the variance by the square of that constant. Those two rules are the whole effect of a linear transformation on spread.

## Theorem (the variance formula)

$\mathrm{Var}(X)=E[(X-\mu)^2]=E[X^2]-\mu^2$ with $\mu=E[X]$, and $\mathrm{Var}(aX+b)=a^2\mathrm{Var}(X)$.

## Proof

Expand the square: $E[(X-\mu)^2]=E[X^2-2\mu X+\mu^2]=E[X^2]-2\mu E[X]+\mu^2=E[X^2]-\mu^2$, using linearity and $E[X]=\mu$. For the scaling, $E[(aX+b)^2]-(a\mu+b)^2=a^2E[X^2]+2ab\mu+b^2-a^2\mu^2-2ab\mu-b^2=a^2(E[X^2]-\mu^2)$.

## Worked example

A Bernoulli variable has $P(X=1)=p$ and $P(X=0)=1-p$. Compute its variance.

**Step 1.** $E[X]=p$.

**Step 2.** $E[X^2]=1^2\cdot p+0^2\cdot(1-p)=p$.

**Step 3.** $\mathrm{Var}(X)=p-p^2=p(1-p)$.

**Step 4.** At $p=0.5$ this is $0.25$, the largest value.

**Answer.** $\mathrm{Var}(X)=p(1-p)$, maximal at $p=0.5$ with value $0.25$.

**Check.** For $p=0.2$ the variance is $0.16$ and the standard deviation $0.4$, and a sum of $n=25$ independent such variables has variance $25\cdot0.16=4$ by additivity.

### Common mistake

writing $\mathrm{Var}(aX)=a\mathrm{Var}(X)$. The factor is squared, so negative $a$ cannot make a variance negative.
