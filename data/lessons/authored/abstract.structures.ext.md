# Ext and Tor

Ext and Tor are the two derived functors of Hom and tensor. On cyclic abelian groups they reduce to a gcd, which makes their size easy to compute.

## Ext

Ext one measures extensions of one module by another. Over the integers, Ext one of Z over m and Z over n is cyclic of order the gcd of m and n. The size of the group is therefore a gcd.

## Tor

Tor one measures the failure of tensor product to be exact. Over the integers it agrees with Ext one on cyclic groups, so its size is the same gcd. The two functors are different in general but coincide in this example.

## Exact sequences

A short exact sequence of vector spaces has dimensions that add. If the sequence runs from A through B to C, the dimension of B is the dimension of A plus the dimension of C. This is the rank-nullity theorem in sequence form.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

A complete answer names the relation, substitutes the quantities in the question and states the result in the language of the concept. Where a second computation is available, compare the two results before moving on.

## Theorem (Ext classifies extensions)

For modules $M, N$ over $R$, the group $\operatorname{Ext}^1_R(M,N)$ classifies short exact sequences $0 \to N \to E \to M \to 0$ up to equivalence, with the zero class corresponding to the split extension. $\operatorname{Ext}^0(M,N) = \operatorname{Hom}(M,N)$.

## Proof

Given an extension, choose a projective resolution $P_1 \to P_0 \to M \to 0$ and lift the map $P_0 \to M$ to $E$; the failure of the lift to factor through $P_1$ produces a cocycle $P_1 \to N$, whose class in $\operatorname{Ext}^1$ is independent of the choices. Conversely a cocycle defines a pushout extension. The zero class means the lift descends, which happens exactly when a splitting exists.

## Worked example

Classify extensions of $\mathbb{Z}/2$ by $\mathbb{Z}/2$ over $\mathbb{Z}$.

**Step 1.** $\operatorname{Ext}^1(\mathbb{Z}/2,\mathbb{Z}/2) \cong \mathbb{Z}/2$ by the universal coefficient computation.

**Step 2.** The two classes are the split $C_2 \times C_2$ and the nonsplit $C_4$.

**Step 3.** Both have order $4$ with a normal $C_2$ quotient.

**Answer.** There are exactly two extensions, as the two-element Ext group predicts.

**Check.** The split one has a subgroup of order $2$ mapping isomorphically to the quotient, and $C_4$ does not, distinguishing the classes concretely.

### Counterexample

Extensions are not classified by the middle group alone, and non-isomorphic extensions can share it. Both $C_4$ and $C_2\times C_2$ have order $4$, but the classification is by equivalence classes of short exact sequences, not by the isomorphism type of $E$; two different classes could in principle produce isomorphic middles with different embeddings. The invariant is the class, and reading it as the middle group loses information.
