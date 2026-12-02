# Maschke's theorem

Maschke's theorem studies Maschke's theorem turns a representation into a direct sum of irreducibles when the characteristic does not divide the group order. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The characteristic condition

The characteristic condition starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Averaging

Averaging carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Semisimple decomposition

Semisimple decomposition interprets the result and checks it against the definition. Compare with a second example and state what the answer means in maschke's theorem.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Maschke's theorem)

Let $G$ be finite and $k$ a field with $\operatorname{char} k \nmid |G|$. Then every $kG$-module is completely reducible: every submodule has a complement.

## Proof

Let $W \subseteq V$ be a submodule. Choose a linear projection $\pi : V \to W$ and average it over the group: $\tilde\pi(v) = \frac{1}{|G|}\sum_{g \in G} g\,\pi(g^{-1}v)$. The scalar $1/|G|$ exists by hypothesis, the averaged map is still a projection onto $W$ because $W$ is stable, and it is $G$-equivariant by construction. Its kernel is a complement to $W$, since $\ker\tilde\pi \cap W = 0$ and $\dim$ sums correctly.

## Worked example

Decompose the permutation representation of $C_3$ on $\mathbb{C}^3$ by cyclic coordinates.

**Step 1.** The invariant line spanned by $(1,1,1)$ is a submodule.

**Step 2.** Its complement is the plane $\{x_1 + x_2 + x_3 = 0\}$.

**Step 3.** The averaging projection onto the line is $\frac13(x_1 + x_2 + x_3)(1,1,1)$.

**Answer.** $\mathbb{C}^3 = \langle(1,1,1)\rangle \oplus \{x_1+x_2+x_3 = 0\}$, with the trivial character and the 2-dimensional one.

**Check.** Over $\mathbb{C}$ the characteristic is $0$, so $3 \nmid 0$ in the required sense, and the decomposition is confirmed by the character degrees $1 + 2 = 3$.

### Counterexample

The divisibility condition is essential. Over $\mathbb{F}_p$ the regular representation of $C_p$ has the trivial submodule spanned by $\sum_g g$, but its complement does not exist: any invariant complement would have to contain a vector with nonzero sum of coordinates, and the only invariant line is the trivial one, which coincides with the given submodule. The averaging argument divides by $p = 0$, and complete reducibility fails.
