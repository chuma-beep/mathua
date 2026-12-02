# Covariance

**Covariance:** a signed measure of how two variables move together, $Cov(X, Y) = E[XY] - E[X]E[Y]$.

## The definition

Covariance is the average of the product of the two centred variables. Expanding the product gives the shortcut form, the mean of the product minus the product of the means, which is usually the faster computation. A positive value means the variables tend to be large together, a negative value that one tends to be large when the other is small.

## Worked: a joint table

A joint mass function on the four pairs from zero to one is proportional to the weights one, one, one and seven. Only the pair with both coordinates one contributes to the product, giving $E[XY] = 0.7$, while each mean is 0.8. The covariance is $0.7 - 0.64 = 0.06$, a small positive value from a strong diagonal pull.

## Properties

Covariance is symmetric and bilinear, so it distributes over sums and pulls out constants. The covariance of a variable with itself is its variance, and independent variables have zero covariance. These properties make covariance the natural inner product on centred variables, and they carry the whole algebra of linear combinations of variables.

## Theorem (covariance and its bilinearity)

$\mathrm{Cov}(X,Y)=E[(X-EX)(Y-EY)]=E[XY]-E[X]E[Y]$, and it is bilinear: $\mathrm{Cov}(aX+bY,Z)=a\mathrm{Cov}(X,Z)+b\mathrm{Cov}(Y,Z)$; independent variables have covariance zero.

## Proof

Expanding the product and using linearity gives $E[XY]-E[X]E[Y]$. Bilinearity follows from linearity of expectation applied to the expanded product. For independence, $E[XY]=\sum_{x,y}xy\,P(X=x)P(Y=y)=E[X]E[Y]$, so the covariance vanishes.

## Worked example

Let $X$ be the first die and $Y$ the sum of two dice. Find $\mathrm{Cov}(X,Y)$.

**Step 1.** $Y=X+Z$ with $Z$ the second die, independent of $X$.

**Step 2.** $\mathrm{Cov}(X,Y)=\mathrm{Cov}(X,X)+\mathrm{Cov}(X,Z)=2.9167+0$.

**Step 3.** So the covariance equals the variance of one die.

**Answer.** $\mathrm{Cov}(X,Y)=2.9167$.

**Check.** The correlation is $2.9167/\sqrt{2.9167\cdot5.8333}=2.9167/4.1260=0.7071$, the value for a sum of two independent equal parts.

### Common mistake

concluding independence from zero covariance. Uncorrelated variables can be dependent, as $X$ uniform on $\{-1,0,1\}$ and $Y=X^2$ show.
