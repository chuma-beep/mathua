# Moore-Penrose pseudoinverse

The Moore-Penrose pseudoinverse extends the inverse to matrices that are not square or not invertible. On a diagonal matrix it simply inverts the nonzero diagonal entries.

## Diagonal pseudoinverse

For a diagonal matrix D, the pseudoinverse D plus has the reciprocal of each nonzero diagonal entry and zero elsewhere. A zero diagonal entry stays zero. This is the simplest case of the singular-value construction.

## Rank

The rank of a diagonal matrix is the number of nonzero diagonal entries. The pseudoinverse has the same rank. Zero rows and columns remain zero in both matrices.

## The product D D plus

Multiplying a diagonal matrix by its pseudoinverse gives a diagonal matrix with 1 where the original entry was nonzero and 0 where it was zero. The trace therefore counts the nonzero diagonal entries. It equals the rank.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Moore–Penrose pseudoinverse)

For $A=U\Sigma V^{\mathsf T}$ define $A^{+}=V\Sigma^{+}U^{\mathsf T}$ with $\Sigma^{+}$ formed by inverting the nonzero singular values and transposing. Then $A^{+}$ is the unique matrix satisfying the four Penrose equations $AA^{+}A=A$, $A^{+}AA^{+}=A^{+}$, $(AA^{+})^{\mathsf T}=AA^{+}$, $(A^{+}A)^{\mathsf T}=A^{+}A$.

## Proof

Substituting the SVD reduces all four identities to the diagonal case, where $\Sigma\Sigma^{+}\Sigma=\Sigma$ and $\Sigma^{+}\Sigma\Sigma^{+}=\Sigma^{+}$ hold entrywise and both products are diagonal hence symmetric. Uniqueness follows because a matrix satisfying the four equations is forced to agree with $A^{+}$ on the range and kernel: $AA^{+}$ must be the orthogonal projection onto $\operatorname{im}A$, and $A^{+}A$ the orthogonal projection onto $(\ker A)^{\perp}$, which pin down $A^{+}$ on all of $\mathbb R^m$.

## Worked example

Take $A=\begin{pmatrix}1&2\end{pmatrix}$ (one row).

**Step 1.** $AA^{\mathsf T}=5$, so $\sigma_1=\sqrt5$, $V$ collects $v_1=(1,2)/\sqrt5$ and its orthogonal complement.

**Step 2.** $\Sigma^{+}=(1/\sqrt5,0)$ in the appropriate shape, so $A^{+}=\sigma_1^{-1}v_1^{\mathsf T}=\frac15\begin{pmatrix}1\\2\end{pmatrix}$.

**Step 3.** Check $AA^{+}=\frac15(1\cdot1+2\cdot2)=1$.

**Answer.** $A^{+}=\begin{pmatrix}0.2\\0.4\end{pmatrix}$.

**Check.** $A^{+}A=\frac15\begin{pmatrix}1&2\\2&4\end{pmatrix}$ which is symmetric and idempotent.

### Common mistake

Inverting zero singular values, or computing $(A^{\mathsf T}A)^{-1}A^{\mathsf T}$ when $A^{\mathsf T}A$ is singular.
