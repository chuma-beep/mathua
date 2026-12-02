# Flat modules

A module is flat when tensoring with it preserves injective maps. Flatness is the module-level form of having no torsion obstructions.

## Definition

An exact sequence stays exact after tensoring with a flat module, for every choice of the other module.

## Examples

Projective modules are flat, \(\mathbb{Q}\) is flat over \(\mathbb{Z}\), and \(\mathbb{Z}/n\) is flat only when \(n=1\).

## Local test

A module is flat exactly when its localisations at maximal ideals are flat.

To check your understanding, tensor a sequence, test the rationals and localise at maximals.

Flatness is tested by tensoring short exact sequences.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Flatness and torsion)

An $R$-module $M$ is flat if the functor $N \mapsto N \otimes_R M$ preserves exact sequences. Every projective module is flat, and over a principal ideal domain flat is equivalent to torsion-free.

## Proof

A projective module is a direct summand of a free module, and direct summands and free modules preserve exactness because tensoring with $R$ is the identity functor. Over a PID, if $M$ has torsion with $rm = 0$ and $r \ne 0$, tensoring the injection $R \xrightarrow{r} R$ with $M$ kills $rm$, so the sequence is not exact; hence flat implies torsion-free. Conversely a torsion-free module over a PID embeds in a vector space, and submodules of free modules over a PID are free, giving flatness.

## Worked example

Decide flatness of $\mathbb{Z}/n\mathbb{Z}$ over $\mathbb{Z}$.

**Step 1.** Tensoring $0 \to \mathbb{Z} \xrightarrow{n} \mathbb{Z}$ with $\mathbb{Z}/n\mathbb{Z}$ gives $0 \to \mathbb{Z}/n \xrightarrow{0} \mathbb{Z}/n$.

**Step 2.** The map is zero, so exactness fails at the left.

**Step 3.** Hence the module is not flat.

**Answer.** $\mathbb{Z}/n\mathbb{Z}$ is not flat over $\mathbb{Z}$ for $n > 1$.

**Check.** It has $n$-torsion, which the torsion criterion forbids, confirming the failure independently of the computation.

### Counterexample

Flatness is not preserved by products in general, and passing to a quotient can destroy it. The product $\prod_p \mathbb{Z}/p$ over all primes is not flat over $\mathbb{Z}$ although each factor is not flat either, so this does not isolate the phenomenon; a cleaner example is that $\mathbb{Q}$ is flat while $\mathbb{Q}/\mathbb{Z}$ is not, because the latter is torsion. Tensor products of flat modules are flat, but arbitrary products need care.
