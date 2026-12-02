# Marginal Distributions

**Marginal distribution:** the distribution of one variable of a pair, obtained by summing the joint mass function over all values of the other variable, or integrating the joint density over it.

## Summing out a variable

For a discrete pair the marginal of $X$ is $p_X(x) = \sum_y p(x, y)$, and the marginal of $Y$ is the symmetric sum. In the continuous case the sum becomes an integral over the other coordinate. The operation simply forgets the second variable, collapsing a table onto one of its margins, and what remains is a genuine one-variable distribution.

## Worked: a joint table

A joint mass function on the four pairs from zero to one is proportional to the weights one, two, three and four. The weights sum to ten, and the pairs with $X = 1$ carry the last two weights, so the marginal probability that $X$ is one is $(3 + 4)/10 = 0.7$. Adding a column of the table is the whole computation.

## Marginals do not determine the joint

Two different joint distributions can share the same pair of marginals, so the margins alone do not describe the dependence. For example, a joint law concentrated on the diagonal and an independent law with the same margins both have those margins, yet they assign very different mass to the off-diagonal cells. The joint law carries strictly more information than the two margins together.

## Theorem (marginals from the joint law)

For a joint mass function $p(x,y)$, the marginal is $p_X(x)=\sum_yp(x,y)$; for a joint density $f(x,y)$ it is $f_X(x)=\int f(x,y)\,dy$. The joint determines the marginals, but not conversely.

## Proof

The events $\{X=x,Y=y\}$ over $y$ are disjoint with union $\{X=x\}$, so additivity gives the discrete sum; in the continuous case the same grouping is the integral over the slice. The converse fails because different joint laws, for instance one with independence and one with strong dependence, share the same marginals.

## Worked example

A joint mass puts $0.1,0.2,0.3$ on $(0,0),(0,1),(1,0)$ and $0.4$ on $(1,1)$. Find the marginals and check independence.

**Step 1.** $p_X(0)=0.3$, $p_X(1)=0.7$.

**Step 2.** $p_Y(0)=0.4$, $p_Y(1)=0.6$.

**Step 3.** $p(0,0)=0.1$ but $0.3\cdot0.4=0.12$, so not independent.

**Answer.** Marginals $X:0.3,0.7$ and $Y:0.4,0.6$; not independent.

**Check.** All four masses sum to 1, and the product check fails at one cell, which is enough to establish dependence.

### Common mistake

assuming that matching marginals determine the joint. Here marginals $0.3,0.7$ and $0.4,0.6$ could also come from the independent table with entries $0.12,0.18,0.28,0.42$.
