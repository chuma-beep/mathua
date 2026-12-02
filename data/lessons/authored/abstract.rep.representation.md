# Group representations

A representation turns each group element into a linear map on a vector space. It lets group questions be answered with matrices and characters.

## Representations

A representation is a homomorphism from a group into the general linear group of a vector space. Its degree is the dimension of that space. The regular representation acts on a space with one basis element per group element.

## Characters

The character of a representation is the trace of each representing matrix. At the identity the trace is the degree. Characters of direct sums add, so the degree of a direct sum is the sum of the degrees.

## Permutation representations

A group acting on a finite set gives a permutation representation on the vector space with basis the set. The character at an element counts its fixed points. A transposition in the natural action of the symmetric group fixes all but two points.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

## Theorem (Representations are modules over the group algebra)

A representation $\rho : G \to GL(V)$ corresponds to a $kG$-module structure on $V$, and subrepresentations correspond to submodules. Two representations are isomorphic exactly when their modules are.

## Proof

Given $\rho$, define the action $(\sum a_g g)\cdot v = \sum a_g \rho(g)v$, which makes $V$ a module because $\rho$ is a homomorphism. Conversely a $kG$-module restricts to an action of each $g$ by an invertible linear map, since $g^{-1}$ provides the inverse, giving a representation. A subspace is stable under all $\rho(g)$ exactly when it is a submodule, and intertwining maps are precisely module homomorphisms.

## Worked example

Describe the regular representation of $C_3$ over $\mathbb{C}$.

**Step 1.** The group algebra $\mathbb{C}C_3$ has dimension $3$, with basis $e, g, g^2$.

**Step 2.** The action is by left multiplication, permuting the basis cyclically.

**Step 3.** Over $\mathbb{C}$ it decomposes as the sum of the three characters, all one-dimensional.

**Answer.** The regular representation is a direct sum of the three irreducible characters of $C_3$.

**Check.** The sum of the squares of the dimensions is $1 + 1 + 1 = 3$, matching the dimension, as the decomposition predicts.

### Counterexample

The correspondence fails in positive characteristic when the group order is not invertible. Over $\mathbb{F}_p$ the regular representation of $C_p$ contains the trivial submodule spanned by $\sum_g g$, but there is no complementary submodule, because the natural projection involves division by $p = 0$. Maschke's theorem requires $\operatorname{char} k \nmid |G|$, and without it the module is indecomposable though reducible.
