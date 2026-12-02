# Joint Probability Mass Functions

**Joint mass function:** for two discrete random variables, $p(x, y) = P(X = x, Y = y)$; the masses are nonnegative and sum to one over all pairs.

## Masses on pairs

The support of a joint distribution is the set of pairs with positive mass, and the masses over that support sum to one. A joint mass function is the discrete analogue of a two-dimensional density, and it is the object from which every question about the pair is answered. A table with rows indexed by $x$ and columns by $y$ is the usual way to display it.

## Worked: normalising a table

A joint mass function on the four pairs from zero to one is proportional to the weights one, two, three and four. The weights sum to ten, so the pair with weight three carries mass $3/10 = 0.3$. Dividing every weight by the total is the same normalisation a one-variable mass function needs, applied cell by cell.

## Marginals and independence

Summing the joint masses over all values of $y$ gives the marginal mass function of $X$, and the symmetric sum gives that of $Y$. The two variables are independent exactly when the joint factors into the product of the marginals for every pair. A joint table therefore shows dependence as a departure from the product of its own row and column totals.

## Theorem (marginals and the independence factorisation)

For a joint mass function $p(x,y)$, the marginals are $p_X(x)=\sum_y p(x,y)$ and $p_Y(y)=\sum_x p(x,y)$, and $X$ and $Y$ are independent exactly when $p(x,y)=p_X(x)p_Y(y)$ for every pair $(x,y)$ with $p(x,y)>0$.

## Proof

The event $X=x$ is the disjoint union over $y$ of the events $\{X=x,Y=y\}$, so its probability is the sum of the joint masses in row $x$. That proves the marginal formula. If the variables are independent, the joint probability of a pair is the product of the two marginal probabilities. Conversely, if the factorisation holds for every pair, then for any sets $A$ and $B$,
$$P(X\in A,Y\in B)=\sum_{x\in A}\sum_{y\in B}p_X(x)p_Y(y)=P(X\in A)P(Y\in B),$$
which is independence.

### Common mistake

assuming that agreement of the marginals determines the joint law. Two different joint tables can share the same row and column totals; the joint carries the dependence, and the marginals do not.
