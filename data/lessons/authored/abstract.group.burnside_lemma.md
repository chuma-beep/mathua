# Burnside's orbit formula

Burnside's lemma counts orbits as the average number of fixed points over the group.

## Formula

The number of orbits is \(\frac{1}{|G|}\sum_{g\in G}|X^g|\).

## Identity

The identity fixes every point, so its fixed-point count is the size of the set.

## Rotations

A cyclic rotation group acts transitively on a regular polygon's vertices, so the orbit count is one.

To check your understanding, sum fixed points, count the set and check transitivity.

Averaging fixed points replaces an orbit count with a group sum.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Burnside's lemma)

Let $G$ act on a finite set $X$. The number of orbits equals $\frac{1}{|G|}\sum_{g \in G}|X^g|$, where $X^g$ is the fixed-point set of $g$.

## Proof

Count the set $S = \{(g,x) : gx = x\}$ in two ways. Summing over $g$ gives $\sum_g |X^g|$. Summing over $x$ gives $\sum_x |G_x|$, and by orbit–stabiliser $|G_x| = |G|/|Gx|$, so this equals $|G|\sum_x 1/|Gx| = |G|\sum_{\text{orbits } O}\sum_{x \in O}1/|O| = |G|\cdot\#\text{orbits}$.

## Worked example

Count the necklaces with four beads, each black or white, up to rotation.

**Step 1.** The group is $C_4$ acting on $2^4 = 16$ colourings.

**Step 2.** Fixed points: identity $16$, rotation by one or three $2$ each, rotation by two $4$.

**Step 3.** The average is $(16 + 2 + 4 + 2)/4 = 24/4 = 6$.

**Answer.** There are $6$ necklaces of length four in two colours.

**Check.** Listing by period: the two constant ones, the alternating one, and three patterns of period four, totalling $6$, matching the average.

### Counterexample

The lemma counts orbits, not fixed points, so replacing the average by a sum gives nonsense. For $C_4$ acting on four beads the sum $\sum_g|X^g| = 24$ is not the number of orbits $6$; dividing by the group order is essential. Similarly, applying the formula to a non-group action, such as a set of maps closed only under a semigroup, breaks the orbit–stabiliser step.
