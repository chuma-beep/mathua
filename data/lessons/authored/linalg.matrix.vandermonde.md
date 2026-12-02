# Vandermonde matrices

A Vandermonde matrix has powers of distinct nodes in each row. Its determinant is the product of all pairwise differences.

## Determinant

For nodes x, y and z, the Vandermonde determinant is (y minus x)(z minus x)(z minus y). The order of the factors follows the row order. A repeated node makes one factor zero and the determinant zero.

## Entries

Row i contains the powers of the i-th node from 0 to n minus 1. The (2,3) entry is the square of the second node. The first column is always all ones.

## Rank

Distinct nodes give a nonzero determinant, so the square Vandermonde matrix has full rank. Repeated nodes reduce the rank. The matrix is the coefficient matrix for polynomial interpolation.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (the Vandermonde determinant)

For distinct $x_1,\dots,x_n$,
$$\det\begin{pmatrix}1&x_1&\cdots&x_1^{n-1}\\\vdots&&&\vdots\\1&x_n&\cdots&x_n^{n-1}\end{pmatrix}=\prod_{1\le i<j\le n}(x_j-x_i)\neq0,$$
so polynomial interpolation at distinct nodes has a unique solution.

## Proof

The determinant is a polynomial in the $x_i$ that vanishes whenever $x_i=x_j$, because then two rows coincide. Hence $x_i-x_j$ divides it for every pair, and the quotient is a constant by degree counting (total degree $\binom n2$ on both sides). Comparing the coefficient of $x_2x_3^2\cdots x_n^{n-1}$ shows the constant is 1.

## Worked example

Take $x_1=1$, $x_2=2$, $x_3=3$.

**Step 1.** The matrix is $\begin{pmatrix}1&1&1\\1&2&3\\1&4&9\end{pmatrix}$.

**Step 2.** The product of differences is $(2-1)(3-1)(3-2)=2$.

**Step 3.** Expansion confirms $\det=2$, nonzero, so the interpolating quadratic through $(1,y_1),(2,y_2),(3,y_3)$ is unique.

**Answer.** $\det=2=\prod_{i<j}(x_j-x_i)$.

**Check.** Row-reducing $R_2-R_1$, $R_3-R_1$ gives $\begin{pmatrix}1&1&1\\0&1&2\\0&3&8\end{pmatrix}$, determinant $8-6=2$, matching.

### Common mistake

Forgetting the orientation: reversing the node order flips the sign, and a repeated node makes the determinant zero, which is the failure of uniqueness.
