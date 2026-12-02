# The exterior derivative

The exterior derivative raises the degree of a form by one. It encodes the gradient, the curl and the divergence in a single operation.

## The differential of a function

For a scalar function f, the exterior derivative df is the one-form of partial derivatives. Its dx coefficient is the partial derivative with respect to x. The gradient is the vector of those coefficients.

## The derivative of a one-form

For a one-form with coefficients that depend on the coordinates, the exterior derivative differentiates each coefficient and wedges its differential with the basis form. The alternating rule cancels repeated directions. For a y dx plus b x dy, the dx wedge dy coefficient is b minus a.

## The three-dimensional exterior derivative

A two-form in R3 has coefficients on dy wedge dz, dz wedge dx and dx wedge dy. Its exterior derivative is a three-form with a single coefficient on dx wedge dy wedge dz. That coefficient is the divergence of the coefficient vector of the two-form.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (the exterior derivative and $d^2 = 0$)

There is a unique family of $\mathbb{R}$-linear maps $d : \Omega^k(U) \to \Omega^{k+1}(U)$ with

1. $df = \sum_i \partial_i f \, dx^i$ on functions,
2. $d(\alpha \wedge \beta) = d\alpha \wedge \beta + (-1)^k \alpha \wedge d\beta$,
3. $d^2 = 0$.

In coordinates, if $\omega = \sum_I f_I dx^I$ then $d\omega = \sum_I df_I \wedge dx^I$.

## Proof

Uniqueness follows from (1) and (2): every form is a sum of terms $f\, dx^{i_1}\wedge\cdots\wedge dx^{i_k}$, and the Leibniz rule reduces $d$ of such a term to $df \wedge dx^I$. For existence, define $d$ by the coordinate formula and check the product rule. For $d^2 = 0$ on a function, compute

$$d(df) = d\Big(\sum_i \partial_i f\, dx^i\Big) = \sum_{i,j} \partial_j \partial_i f\, dx^j \wedge dx^i.$$

The $(i,j)$ and $(j,i)$ terms cancel: the second derivatives agree by equality of mixed partials, while $dx^j \wedge dx^i = -\,dx^i \wedge dx^j$. The general case follows from the product rule and the fact that every term contains a $d$ of a coefficient times basis forms.

## Worked example

Let $\omega = x^2 y\, dz$ on $\mathbb{R}^3$.

**Step 1.** Compute the differential of the coefficient: $d(x^2 y) = 2xy\, dx + x^2\, dy$.

**Step 2.** Apply the Leibniz rule with $dx^I = dz$: $d\omega = (2xy\, dx + x^2\, dy) \wedge dz$.

**Step 3.** Distribute: $2xy\, dx \wedge dz + x^2\, dy \wedge dz$.

**Answer.** $d\omega = 2xy\, dx \wedge dz + x^2\, dy \wedge dz$.

**Check.** Apply $d$ again: $d(2xy\, dx\wedge dz) = (2y\, dx + 2x\, dy)\wedge dx \wedge dz$, whose first term has $dx \wedge dx = 0$ and second $dy \wedge dx \wedge dz$; similarly the second term contributes $2x\, dx \wedge dy \wedge dz$. The two are opposite, so $d^2\omega = 0$ as required.

### Common mistake

Dropping the sign in the Leibniz rule. For a $k$-form the factor is $(-1)^k$, so a $1$-form picks up a minus sign on the second term; ignoring it reverses the sign of every term with an odd-degree factor.
