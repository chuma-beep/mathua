# The Pfaffian

The Pfaffian is the square root of the determinant of an alternating matrix. It is defined only in even dimension and is a polynomial in the entries.

## Definition

For an alternating matrix of order 2m, the Pfaffian is a sum over perfect matchings of the indices. Each matching contributes the product of its entries with a sign.

## Terms

The number of perfect matchings of 2m indices is (2m-1)!!. For order four that is three terms, and for order six it is fifteen.

## Square

The square of the Pfaffian equals the determinant. This identity is why Pfaffians appear in fermionic integrals and in the theory of alternating forms.

To check your understanding, sum over matchings, count matchings and relate to the determinant.

The Pfaffian is the alternating analogue of the determinant, defined by pairings rather than permutations.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Pfaffian squares to the determinant)

For a skew-symmetric $2n\times2n$ matrix $A$ the Pfaffian $\mathrm{Pf}(A)$ satisfies $\mathrm{Pf}(A)^2=\det A$, and $\mathrm{Pf}(Q^{\mathsf T}AQ)=\det(Q)\mathrm{Pf}(A)$.

## Proof

Expand the determinant as a sum over permutations and group the terms into pairs related by reversing the $n$ transpositions $(1\,2),(3\,4),\dots$; the skew-symmetry makes each pair equal, and the surviving sum is exactly the square of the Pfaffian expansion. The transformation rule follows from applying the identity to $Q^{\mathsf T}AQ$ and taking square roots with the correct sign, fixed by continuity from $Q=I$.

## Worked example

Take the block diagonal $A=\mathrm{diag}\bigl(\begin{pmatrix}0&1\\-1&0\end{pmatrix},\begin{pmatrix}0&2\\-2&0\end{pmatrix}\bigr)$.

**Step 1.** The Pfaffian of a single block $\begin{pmatrix}0&a\\-a&0\end{pmatrix}$ is $a$.

**Step 2.** For the block diagonal it is the product $1\cdot2=2$.

**Step 3.** The determinant is $1^2\cdot2^2=4=2^2$.

**Answer.** $\mathrm{Pf}(A)=2$ and $\det A=4$.

**Check.** Both blocks have determinant $a^2$, so the product is 4, the square of 2.

### Common mistake

Forgetting that the definition needs an even size and a fixed pairing; a general skew matrix of odd size has determinant zero and no Pfaffian.
