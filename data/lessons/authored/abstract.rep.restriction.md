# Restriction of representations

Restriction turns a representation of a group into one of a subgroup. Induction goes the other way and the two are adjoint.

## Definition

Restriction forgets the action of elements outside the subgroup.

## Dimension

Restriction preserves the dimension of the representation.

## Index

The index of the subgroup is the number of cosets used in the induced representation.

To check your understanding, keep the subgroup action, compare dimensions and count cosets.

Restriction is the forgetful half of the induction adjunction.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Restriction and its character)

For $H \le G$ and a representation $V$ of $G$, restriction to $H$ is a representation with character $\chi_V|_H$, the ordinary character evaluated on elements of $H$. An irreducible of $G$ restricts to a direct sum of irreducibles of $H$, with multiplicities computed by inner products over $H$.

## Proof

The restriction is a homomorphism $H \to GL(V)$ by composing with the inclusion, so it is a representation, and the trace formula is immediate because the matrices are the same. Complete reducibility over $\mathbb{C}$ gives the decomposition, and the multiplicity of an irreducible $\psi$ is $\langle \chi_V|_H, \psi\rangle_H$ by the orthogonality relations applied inside $H$.

## Worked example

Restrict the standard representation of $S_3$ to $A_3$.

**Step 1.** $A_3$ is cyclic of order $3$, and the restricted character takes values $2$ at the identity and $-1$ at the two 3-cycles.

**Step 2.** The characters of $A_3$ are the three linear ones with values on a generator $\omega, \omega^2, 1$.

**Step 3.** The restriction is $\omega \oplus \omega^2$, of dimension $2$.

**Answer.** The standard representation restricts to the sum of the two nontrivial characters of $A_3$.

**Check.** The inner product $\langle \chi|, \omega\rangle = (2 + (-1)\omega^2 + (-1)\omega)/3 = 1$, confirming one copy of each.

### Counterexample

Restriction need not stay irreducible, and the trivial representation restricted to a subgroup is still trivial, so irreducibility can persist; the failure is in the other direction. Restricting the 2-dimensional irreducible of $S_3$ to the order-2 subgroup gives two copies of the trivial character, since the transposition acts with trace $0$ and eigenvalues $1, -1$; two distinct eigenvalues mean the restriction splits completely. Clifford's theorem describes the general structure.
