# Completions of rings

Completion passes to inverse limits of quotients by powers of an ideal. It adds limits that the ring did not contain.

## Definition

The \(I\)-adic completion is the inverse limit of the rings \(R/I^n\).

## Example

The completion of \(\mathbb{Z}\) at \((p)\) is the ring of \(p\)-adic integers.

## Stages

The \(n\)-th stage is the quotient \(R/I^n\), and the first stage is \(R/I\).

To check your understanding, take quotients, localise at p and index the stages.

Completion replaces a ring by its formal neighbourhood.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Completion with respect to an ideal)

Let $R$ be a ring and $I$ an ideal. The completion $\hat R = \varprojlim R/I^n$ is a ring, and the natural map $R \to \hat R$ is injective exactly when $\bigcap_n I^n = (0)$. For a Noetherian local ring, completion is exact on finitely generated modules.

## Proof

The inverse limit of the rings $R/I^n$ with the projection maps is a ring under componentwise operations, since the transition maps are ring homomorphisms. An element maps to zero exactly when it lies in every $I^n$, giving the injectivity criterion. Exactness for finitely generated modules over a Noetherian local ring follows from Artin–Rees, which controls the growth of $I^n M$ and makes the limit sequence exact.

## Worked example

Compute the $p$-adic completion of $\mathbb{Z}$.

**Step 1.** The quotients are $\mathbb{Z}/p^n\mathbb{Z}$.

**Step 2.** The inverse limit consists of compatible residue sequences, the $p$-adic integers.

**Step 3.** The map $\mathbb{Z} \to \mathbb{Z}_p$ is injective because only $0$ is divisible by every power of $p$.

**Answer.** $\hat{\mathbb{Z}} = \mathbb{Z}_p$, the ring of $p$-adic integers.

**Check.** The element $p$ is not nilpotent and no nonzero integer is divisible by all powers of $p$, so the intersection $\bigcap p^n\mathbb{Z}$ is zero, matching injectivity.

### Counterexample

Completing can lose information when the ideal is not separating. Take $R = k[x]/(x^2)$ and $I = (x)$; then $I^2 = (0)$, so every quotient $R/I^n$ is $R$ itself and the completion is $R$, gaining nothing. Worse, for a non-Noetherian ring the completion map can fail to be injective: with $R = k[x_1, x_2, \ldots]/(x_1, x_2^2, x_3^3, \ldots)$ and $I$ the maximal ideal, some nonzero elements lie in every power and are annihilated by completion.
