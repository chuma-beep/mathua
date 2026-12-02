# Wedge products of vectors

The wedge product combines vectors into alternating multivectors. A wedge of k vectors is nonzero exactly when they are linearly independent.

## Construction

The wedge product is bilinear and alternating. In coordinates the components of a wedge are the minors of the matrix whose columns are the vectors.

## Independence

A wedge of k vectors vanishes exactly when the vectors are dependent. The top wedge in dimension n therefore detects a basis.

## Grading

The k-th exterior power has dimension C(n,k). Its basis is indexed by k-element subsets of a basis of the original space.

To check your understanding, expand a wedge, detect dependence and count k-subsets.

The wedge product packages determinants into a graded algebra.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (graded anticommutativity)

For forms $\alpha$ of degree $k$ and $\beta$ of degree $l$, $\alpha\wedge\beta=(-1)^{kl}\beta\wedge\alpha$; in particular $\alpha\wedge\alpha=0$ when $k$ is odd.

## Proof

Both sides are alternating and multilinear in the combined arguments, so it suffices to check on coordinate forms: $dx^I\wedge dx^J$ versus $dx^J\wedge dx^I$ differ by moving $kl$ basis elements past each other one at a time, each move contributing a sign $-1$, so the total sign is $(-1)^{kl}$. For odd $k$, $\alpha\wedge\alpha=(-1)^{k^2}\alpha\wedge\alpha=-\alpha\wedge\alpha$, hence zero over a field of characteristic not two.

## Worked example

In $\mathbb R^2$ compute $(\alpha\wedge\beta)(e_1,e_2)$ with $\alpha=dx$, $\beta=dy$.

**Step 1.** $\alpha\wedge\beta=dx\wedge dy$ gives $1$ on $(e_1,e_2)$.

**Step 2.** $\beta\wedge\alpha=dy\wedge dx$ gives $-1$, consistent with $(-1)^{1\cdot1}=-1$.

**Step 3.** $dx\wedge dx=0$ and $dy\wedge dy=0$.

**Answer.** $dx\wedge dy=-\,dy\wedge dx$.

**Check.** The determinant interpretation gives the same sign, since swapping two columns flips it.

### Common mistake

Forgetting the sign when exchanging forms of odd degree, which produces the wrong sign in volume and determinant formulas.
