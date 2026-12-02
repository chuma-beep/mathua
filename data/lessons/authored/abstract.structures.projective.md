# Projective modules

A projective module is a direct summand of a free module. It lifts maps along surjections, which makes it the right notion for splitting sequences.

## Definition

Every surjection onto a projective module splits, so the module is a direct summand of a free module.

## Lifting

A map from a projective module into a quotient lifts to the source.

## Rank

Finitely generated projective modules over a local ring are free, so rank is well defined there.

To check your understanding, find a free cover, draw the square and localise.

Projective modules behave like free modules without being free.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Characterisations of projective modules)

An $R$-module $P$ is projective if every surjection $M \to P$ splits, equivalently if $\operatorname{Hom}(P,-)$ is exact, equivalently if $P$ is a direct summand of a free module.

## Proof

If $P$ is a summand of a free module $F = P \oplus Q$, then a surjection $M \to P$ lifts by first lifting the composite $F \to P$ to $M$ using freeness, then restricting. Conversely if every surjection splits, take a surjection $F \to P$ from a free module; it splits, so $P$ is a summand. Exactness of $\operatorname{Hom}(P,-)$ is the same lifting property read in the Hom sequence.

## Worked example

Show that a vector space is projective over a field.

**Step 1.** Every module over a field is free, hence a direct summand of itself.

**Step 2.** So it is projective by the summand criterion.

**Step 3.** Concretely, any surjection onto a vector space splits by choosing a basis and preimages.

**Answer.** Every vector space is projective over its field.

**Check.** The splitting uses the axiom of choice for a basis, which is exactly the freeness input, and the resulting section is linear.

### Counterexample

Projective does not imply free, so the summand criterion is strictly weaker than freeness. Over $R = \mathbb{Z}/6$, the Chinese remainder decomposition gives $\mathbb{Z}/6 \cong \mathbb{Z}/2 \oplus \mathbb{Z}/3$, so $\mathbb{Z}/2$ is projective as an $R$-module, being a summand of the free module $R$. But $\mathbb{Z}/2$ is not free, since it has two elements and any free module over $R$ has a multiple of six elements. Projectivity is a splitting property, not a basis property.
