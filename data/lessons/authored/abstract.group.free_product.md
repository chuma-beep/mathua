# Free products

Free products studies a free product places two groups side by side so that only relations inside the factors survive. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Reduced words and rank

Reduced words and rank starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Abelianisation rank

Abelianisation rank carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Normal forms

Normal forms interprets the result and checks it against the definition. Compare with a second example and state what the answer means in free products.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (The free product and its universal property)

The free product $G * H$ consists of alternating words in nonidentity elements of $G$ and $H$, with reduction of adjacent letters from the same factor. It is a group containing $G$ and $H$, and any homomorphisms $G \to K$, $H \to K$ extend uniquely to $G * H \to K$.

## Proof

Reduction terminates because each step shortens the word, and the reduced form is unique: two reduction sequences can be joined by a diamond argument, since reductions in disjoint positions commute and overlapping ones confluent. Associativity follows from uniqueness of the reduced product, the empty word is the identity, and inverses are obtained by reversing and inverting. The universal property holds by defining the extension letterwise, which is well defined because the relations of $G * H$ are only those inside each factor.

## Worked example

Describe $C_2 * C_2$.

**Step 1.** Words alternate between the two nonidentity elements $a$ and $b$, so reduced words are $abab\cdots$ or $baba\cdots$.

**Step 2.** The group is infinite, since no power of $ab$ is trivial.

**Step 3.** It is the infinite dihedral group, acting on the line by reflections.

**Answer.** $C_2 * C_2 \cong D_\infty$, the infinite dihedral group.

**Check.** The element $ab$ acts as a translation by two units, giving infinite order, while $a$ and $b$ are reflections, matching the geometry.

### Counterexample

The free product is much larger than the direct product, and conflating them is a real error. For $C_2 * C_3$ the group is infinite, being the modular group $PSL_2(\mathbb{Z})$, whereas $C_2 \times C_3 \cong C_6$ has order $6$. The free product imposes no commutation between the factors, and that absence of relations is exactly what produces the infinite order.
