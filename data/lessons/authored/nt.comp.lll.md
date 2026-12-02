# Lattice reduction

The LLL algorithm finds a short basis for a lattice. Short vectors turn number-theoretic problems into linear algebra.

## The goal

A lattice is the integer span of a set of vectors. A reduced basis has short, nearly orthogonal vectors, which makes the lattice's structure visible.

## The approximation

LLL does not find the shortest vector in general. It guarantees a vector within a factor that grows exponentially in the dimension.

## Applications

Lattice reduction breaks knapsack cryptosystems and finds small solutions to integer relations. It is also a building block for stronger reduction algorithms.

To check your understanding, describe the lattice, state the factor and attack a knapsack.

LLL is an approximation algorithm, and its exponential factor is the price of staying polynomial in the dimension.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (LLL returns a short vector)

For a lattice of rank $n$ with basis $b_1,\dots,b_n$, the LLL algorithm produces a reduced basis whose first vector satisfies $\lVert b_1\rVert\le 2^{(n-1)/2}\det(L)^{1/n}$, in time polynomial in the input size.

## Proof

The algorithm alternately size-reduces a vector against the earlier Gram-Schmidt vectors and swaps neighbours when the Lovász condition fails. Each swap decreases the product of the squared Gram-Schmidt norms by at least $3/4$, so there are finitely many; at termination $\lVert b_1\rVert\le 2^{(i-1)/2}\lVert b_i^{*}\rVert$ for every $i$, and multiplying those inequalities over $i$ and taking the $n$-th root bounds $b_1$ by the determinant.

## Worked example

Reduce the basis $(7,3),(2,5)$.

**Step 1.** $\lVert b_1\rVert^2=58$, and the projection coefficient is $\mu=(2\cdot 7+5\cdot 3)/58=29/58=1/2$, so size reduction with the nearest integer $1$ replaces $b_2$ by $b_2-b_1=(-5,2)$.

**Step 2.** $\lVert(-5,2)\rVert^2=29<58=\lVert b_1\rVert^2$, so swap: the new first vector is $(-5,2)$.

**Step 3.** The determinant is $7\cdot 5-3\cdot 2=29$, so the bound is $2^{1/2}\cdot 29^{1/2}\approx 7.62$ against the achieved $\sqrt{29}\approx 5.39$.

**Answer.** The reduced basis is $(-5,2),(2,5)$, whose first vector is strictly shorter than the original.

**Check.** $\sqrt{29}<7.62$, so the guarantee holds with room to spare.

### Common mistake

Rounding $\mu$ toward zero instead of to the nearest integer. Size reduction requires the nearest integer, and truncation can leave the vector longer than the bound allows.
