# Conditional Expectation

**Conditional expectation:** the mean of $X$ computed inside the slice where $Y$ takes a given value, $E[X \mid Y = y] = \sum_x x \, p(x \mid y)$.

## Conditioning on a value

Conditioning fixes the value of $Y$ and turns the joint law into the conditional law $p(x \mid y) = p(x, y)/p_Y(y)$. The conditional mean is then the weighted average of $X$ within that slice, using the conditional masses as weights. It reports the centre of the slice rather than of the whole distribution.

## Worked: a column of the table

A joint mass function on the four pairs from zero to one is proportional to the weights one, one, three and one. Conditioning on $Y$ equal to zero leaves the pairs with weights one and three, so $X$ is one with conditional probability $3/(1 + 3) = 0.75$ and the conditional mean is 0.75. Conditioning on the other value would use the other two weights.

## A function of the conditioning variable

The conditional expectation $E[X \mid Y]$ is itself a random variable, since it depends on the value that $Y$ turns out to take. Reading it as a function of $Y$ is what lets its own mean be taken, and that is the step behind the law of total expectation. Conditioning is therefore an operation on the whole distribution, not on a single number.

## Theorem (conditional expectation as a random variable)

For a discrete $Y$, $E[X\mid Y=y]=\sum_xx\,p_{X\mid Y}(x\mid y)$, and $g(Y)=E[X\mid Y]$ is itself a random variable with $E[g(Y)]=E[X]$.

## Proof

The inner sum is a function of $y$, so $g(Y)$ is a random variable. Its expectation is $\sum_yg(y)P(Y=y)=\sum_y\sum_xx\,P(X=x\mid Y=y)P(Y=y)=\sum_y\sum_xx\,P(X=x,Y=y)=\sum_xx\,P(X=x)=E[X]$, regrouping a nonnegative double sum, with absolute convergence assumed.

## Worked example

Roll a fair die; if the result is $y$, toss $y$ fair coins and let $X$ be the number of heads. Find $E[X]$.

**Step 1.** $E[X\mid Y=y]=y/2$.

**Step 2.** So $E[X]=E[Y/2]=3.5/2=1.75$.

**Step 3.** Directly, $E[X]=\sum_y(y/2)(1/6)=21/12=1.75$.

**Answer.** $E[X]=1.75$.

**Check.** The tower property gives the same value as the direct sum over the joint distribution, and the conditional means range from $0.5$ to $3$.

### Common mistake

averaging the conditional means with equal weights when the conditioning variable is not uniform. Here $Y$ happens to be uniform, but for a loaded die the weights are $P(Y=y)$.
