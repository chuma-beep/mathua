# Schur's lemma

Schur's lemma studies Schur's lemma constrains maps between irreducible representations. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Endomorphisms

Endomorphisms starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Division algebras

Division algebras carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Intertwiners

Intertwiners interprets the result and checks it against the definition. Compare with a second example and state what the answer means in schur's lemma.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Schur's lemma)

Let $V, W$ be irreducible $kG$-modules over an algebraically closed field $k$. A $G$-equivariant linear map $T : V \to W$ is either zero or an isomorphism, and if $V = W$ then $T = \lambda I$ for some $\lambda \in k$.

## Proof

The kernel of $T$ is a submodule of $V$, so it is $0$ or $V$; the image is a submodule of $W$, so it is $0$ or $W$. A nonzero map therefore has zero kernel and full image, hence is an isomorphism. If $V = W$, then $T$ has an eigenvector because $k$ is algebraically closed; the corresponding eigenspace is a nonzero submodule, hence all of $V$, so $T = \lambda I$.

## Worked example

Count the equivariant endomorphisms of an irreducible complex representation.

**Step 1.** By Schur, every such endomorphism is a scalar.

**Step 2.** The scalars form a 1-dimensional space over $\mathbb{C}$.

**Step 3.** So $\operatorname{End}_{kG}(V) \cong \mathbb{C}$.

**Answer.** The endomorphism ring is $\mathbb{C}$ itself, and its dimension is $1$.

**Check.** This matches the orthogonality relation $\langle\chi,\chi\rangle = 1$ for an irreducible character, since the endomorphism dimension equals that inner product.

### Counterexample

Algebraic closure matters, and over $\mathbb{R}$ Schur's lemma takes a weaker form. The 2-dimensional real representation of $C_3$ by rotation on $\mathbb{R}^2$ is irreducible over $\mathbb{R}$, but the rotation by $120^\circ$ is an equivariant endomorphism that is not a scalar multiple of the identity; it satisfies $T^2 + T + 1 = 0$. Non-scalar endomorphisms exist because the characteristic polynomial has no real root, and the division algebra of endomorphisms is $\mathbb{C}$, not $\mathbb{R}$.
