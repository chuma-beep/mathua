# Cellular Homology

Cellular homology counts holes by building a space from balls and doing linear
algebra on how they attach. A **CW complex** is assembled inductively: start
with 0-cells (points), attach 1-cells (intervals) by gluing endpoints to the
0-skeleton, attach 2-cells (disks) along loops in the 1-skeleton, and so on.
Spheres, tori, projective spaces, and most spaces in practice admit small CW
structures.

## The Cellular Chain Complex

Let \(C_n(X)\) be the free abelian group on the \(n\)-cells of \(X\). The
**cellular boundary** \(d_n: C_n \to C_{n-1}\) records, for each \(n\)-cell,
the degree with which its attaching map wraps each \((n-1)\)-cell. These maps
satisfy \(d_{n-1} \circ d_n = 0\), forming a chain complex
\(\dots \to C_2 \xrightarrow{d_2} C_1 \xrightarrow{d_1} C_0 \to 0\).

## Cycles Modulo Boundaries

Cellular homology is \(H_n(X) = \ker d_n / \operatorname{im} d_{n+1}\): cycles
modulo boundaries. A class survives exactly when it wraps a hole no higher
cell fills. Because \(d^2 = 0\) is automatic, computing homology is Smith
normal form on integer matrices, which is why this is the computable version
of the theory.

## Sample Computations

The \(n\)-sphere \(S^n\) has one 0-cell and one \(n\)-cell with constant
attaching map (degree 0), so \(H_n(S^n) \cong \mathbb{Z}\) and all other
reduced groups vanish: one \(n\)-dimensional hole, nothing else.

The torus \(T\) has one 0-cell, two 1-cells \(a, b\), and one 2-cell attached
along the commutator \(aba^{-1}b^{-1}\). Abelianizing kills the commutator, so
\(d_2 = 0\) and \(H_1(T) \cong \mathbb{Z} \oplus \mathbb{Z}\),
\(H_2(T) \cong \mathbb{Z}\): two independent loops and one enclosed void. The
Klein bottle differs by one sign in the attaching word, giving
\(H_1 \cong \mathbb{Z} \oplus \mathbb{Z}/2\): torsion records the twist.

## Theorem

**Theorem.** Let $X$ be a CW complex with $n$-skeleta $X^{(n)}$ and attaching maps of degree data recorded in the cellular chain groups $C_n = H_n(X^{(n)}, X^{(n-1)})$, free abelian on the $n$-cells. Then the cellular chain complex

$$\cdots \to C_{n+1} \xrightarrow{d_{n+1}} C_n \xrightarrow{d_n} C_{n-1} \to \cdots$$

computes the singular homology: $H_n^{\mathrm{cell}}(X) \cong H_n(X)$ for all $n$.

## Proof

The triple $(X^{(n)}, X^{(n-1)}, X^{(n-2)})$ gives a long exact sequence in singular homology. Because $X^{(n)}/X^{(n-1)}$ is a wedge of $n$-spheres and the pair $(X^{(n)}, X^{(n-1)})$ is excisive, $H_k(X^{(n)}, X^{(n-1)}) = 0$ for $k \neq n$ and equals $C_n$ for $k = n$. So the long exact sequence breaks into short exact sequences

$$0 \to H_n(X^{(n)}) \to C_n \xrightarrow{d_n} C_{n-1} \to H_{n-1}(X^{(n-1)}) \to 0,$$

where $d_n$ is the boundary map of the triple, given on a cell by the degrees of the attaching map composed with the collapsing map. Chasing these sequences for all $n$ shows $H_n(X) = \ker d_n / \mathrm{im}\, d_{n+1}$, because homology of $X$ is carried by the $n$-skeleton once $n$ is fixed: cells of dimension above $n+1$ do not affect $H_n$, and $H_n(X^{(n-1)}) = 0$.

## Worked example

Compute $H_*(\mathbb{RP}^2)$ from its cell structure: one $0$-cell, one $1$-cell attached by a degree $2$ map, one $2$-cell attached by the degree $1$ map $S^1 \to \mathbb{RP}^1$.

**Step 1.** $C_0 = \mathbb{Z}$, $C_1 = \mathbb{Z}$, $C_2 = \mathbb{Z}$.

**Step 2.** $d_1 = 0$ because the $1$-cell has both endpoints at the $0$-cell with opposite orientations cancelling. $d_2$ is multiplication by the degree of the attaching map, which is $2$.

**Step 3.** $H_0 = \mathbb{Z}/\mathrm{im}\,d_1 = \mathbb{Z}$, $H_1 = \ker d_1 / \mathrm{im}\, d_2 = \mathbb{Z}/2\mathbb{Z}$, $H_2 = \ker d_2 = 0$.

**Answer.** $H_*(\mathbb{RP}^2) = (\mathbb{Z}, \mathbb{Z}/2, 0, \dots)$.

**Check.** The Euler characteristic from the cell count is $1 - 1 + 1 = 1$, and from homology with field coefficients $\mathbb{Z}/2$ it is $1 - 1 + 0 = 0$ in characteristic two, consistent with the non-orientability detected by the torsion.

### Counterexample

The cellular complex computes homology only when the filtration by skeleta is a CW structure; an arbitrary filtration by closed subspaces does not give a chain complex computing $H_*$. The subspace $X = \{1/n : n \ge 1\} \cup \{0\}$ of $\mathbb{R}$ filtered by $X_0 = \{0\}$, $X_1 = X$ has no cells in the CW sense, and the degree data of the "attaching maps" is meaningless, so the formula would give the wrong answer for a space whose homology is that of a countable discrete set together with a limit point.
