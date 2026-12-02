# Frobenius reciprocity

Frobenius reciprocity says induction and restriction are adjoint functors. Multiplicities can be computed on either side.

## Statement

The multiplicity of an irreducible in an induced representation equals the multiplicity of its restriction in the original.

## Dimension

Inducing a representation of dimension d along a subgroup of index k gives dimension dk.

## Multiplicity

Reciprocity computes a multiplicity as an inner product on the smaller group.

To check your understanding, induce the representation, multiply the dimension and take the inner product.

Reciprocity moves a computation between a group and a subgroup.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Frobenius and the number of irreducibles)

The number of irreducible complex representations of a finite group equals the number of conjugacy classes. Frobenius's construction produces a representation from any subgroup and a character, and the induced character formula is $\operatorname{Ind}_H^G\psi(g) = \frac{1}{|H|}\sum_{x \in G,\ x^{-1}gx \in H}\psi(x^{-1}gx)$.

## Proof

The class functions on $G$ form a vector space of dimension equal to the number of classes, and the irreducible characters are an orthonormal basis by the orthogonality relations; hence their number equals the dimension, which is the number of classes. The induced character formula is a direct computation of the trace of the induced operator in the permutation-like basis coming from a set of coset representatives, counting the cosets fixed by $g$.

## Worked example

Count the irreducible complex representations of $D_4$.

**Step 1.** $D_4$ has order $8$ and five conjugacy classes: $\{e\}$, $\{r^2\}$, two classes of reflections, and the rotations $\{r, r^3\}$.

**Step 2.** So there are five irreducibles.

**Step 3.** Four are 1-dimensional and one is 2-dimensional, since $1+1+1+1+4 = 8$.

**Answer.** $D_4$ has five irreducible complex representations.

**Check.** The sum of squared dimensions equals the group order, and the abelianisation $V_4$ accounts for the four linear characters.

### Counterexample

Over a field of characteristic dividing $|G|$ the count fails, so the theorem is specific to the semisimple case. For $C_2$ over $\mathbb{F}_2$ there is one conjugacy class and one simple module, which happens to agree, but for $C_3$ over $\mathbb{F}_3$ there is one simple module although there are three classes. Modular representation theory replaces the count with Brauer characters and blocks, and the classical statement does not survive.
