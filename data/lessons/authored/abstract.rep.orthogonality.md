# Orthogonality relations

Characters of irreducible representations are orthonormal. The regular character decomposes with multiplicities equal to degrees.

## Inner product

The inner product of two irreducible characters is one when they agree and zero otherwise.

## Sum of squares

The sum of the squares of the irreducible degrees equals the order of the group.

## Class count

The number of irreducible characters equals the number of conjugacy classes.

To check your understanding, average over the group, square the degrees and count classes.

Orthogonality turns character theory into linear algebra.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Orthogonality relations)

For irreducible characters $\chi_i$ of a finite group $G$ over $\mathbb{C}$, $\langle\chi_i,\chi_j\rangle = \delta_{ij}$, and the columns satisfy $\sum_i \chi_i(g)\overline{\chi_i(h)} = 0$ for $g, h$ in different conjugacy classes, with value $|C_G(g)|$ when $g$ and $h$ are conjugate.

## Proof

The row relations follow from Schur's lemma applied to the averaging operator $T = \frac{1}{|G|}\sum_g \overline{\chi_j(g)}\rho_i(g)$, which is equivariant, hence zero when $i \ne j$ and a scalar when $i = j$; taking traces gives the inner products. The column relations follow by applying the same argument to the regular representation and using the identity between the character table and its conjugate transpose, which is invertible because the rows are orthonormal.

## Worked example

Check orthogonality for the character table of $S_3$.

**Step 1.** The characters are the trivial $(1,1,1)$, the sign $(1,-1,1)$ and the standard $(2,0,-1)$.

**Step 2.** $\langle \text{trivial}, \text{standard}\rangle = (2 + 0 - 2)/6 = 0$.

**Step 3.** $\langle \text{standard}, \text{standard}\rangle = (4 + 0 + 2)/6 = 1$.

**Answer.** The rows are orthonormal, and the column of the identity gives $1^2 + 1^2 + 2^2 = 6 = |S_3|$.

**Check.** The sum of the squares of the dimensions equals the group order, which is the column relation at the identity.

### Counterexample

Orthogonality fails over a field of positive characteristic dividing the group order, which is why the theorem is over $\mathbb{C}$. For $C_2$ over $\mathbb{F}_2$ the only simple module is the trivial one, since the group algebra is $\mathbb{F}_2[x]/(x^2-1) = \mathbb{F}_2[x]/(x+1)^2$, and the squared dimension $1$ does not sum to $|G| = 2$. The group algebra is not semisimple, and character theory collapses.
