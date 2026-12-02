# The Law of Total Expectation

**Law of total expectation:** the overall mean is the average of the conditional means, $E[X] = E[E[X \mid Y]]$, where the outer average uses the distribution of $Y$.

## Averaging the conditional means

The law says that computing a mean in slices and then averaging the slice means with the probabilities of the slices recovers the original mean. No independence is needed, only that the slices partition the outcomes. This is often the easiest route when the conditional problem is simple but the joint one is not.

## Worked: two groups

A variable $Y$ is one with probability one half, and the conditional mean of $X$ is one when $Y$ is zero and three when $Y$ is one. The overall mean is $(1/2)(1) + (1/2)(3) = 2$, the plain midpoint. Unequal group probabilities would pull the answer toward the larger group.

## The tower property

Writing the law as $E[E[X \mid Y]] = E[X]$ emphasises that conditioning and then averaging is the identity. Applying it twice, first on $Y$ and then on a finer variable, telescopes to the same mean. The property is what makes conditional expectation a projection of one variable onto the information carried by another.

## Theorem (the tower property)

$E\bigl[E[X\mid Y]\bigr]=E[X]$, and more generally $E[X\mid\mathcal G]=E\bigl[E[X\mid\mathcal H]\mid\mathcal G\bigr]$ for $\mathcal G\subseteq\mathcal H$; conditioning on more information and then averaging recovers the coarser conditional expectation.

## Proof

The first identity is the computation of the previous result. For the second, both sides are $\mathcal G$-measurable, so it suffices to check they integrate the same way against indicators of $\mathcal G$-sets: $\int_GE[X\mid\mathcal H]dP=\int_GXdP=\int_GE[X\mid\mathcal G]dP$ by the defining property of conditional expectation applied twice.

## Worked example

A two-stage experiment: a coin with success probability $p$ is chosen uniformly from $p\in\{0.3,0.7\}$, then flipped twice. Find the expected number of successes.

**Step 1.** Given $p$, the count has mean $2p$.

**Step 2.** Average over $p$: $E[X]=2\cdot(0.3+0.7)/2=1$.

**Step 3.** Directly, the mixture gives $P(\text{success})=0.5$, so the expected count is $2\cdot0.5=1$.

**Answer.** $E[X]=1$.

**Check.** Both routes agree: the mixture success probability is the average of $0.3$ and $0.7$, so two trials give mean 1.

### Common mistake

conditioning on the value of $X$ rather than $p$ in the first step, which reverses the direction of the tower property and produces a tautology.
