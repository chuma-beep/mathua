# Burnside's Lemma

## Symmetry and Orbits

When configurations are considered the same up to rotation or reflection, the objects of interest are orbits of a group action. Burnside's lemma counts orbits by averaging the number of configurations fixed by each group element.

The group is usually a cyclic group of rotations or a dihedral group of rotations and reflections. Each element permutes the positions, and a configuration is fixed when every position receives the same colour as its image.

The average is over group elements, not over configurations, which is what makes the count tractable.

## Fixed Configurations

A rotation of n positions by d steps splits the positions into cycles of length n divided by the greatest common divisor of n and d. A colouring is fixed by that rotation exactly when every cycle is constant.

With k colours, a rotation with c cycles therefore fixes k to the power c configurations. Reflections require separate cycle counts because their cycle structure differs from rotations.

Listing the cycle count for every group element is the main computational step.

## Counting the Orbits

Add the fixed counts over all group elements and divide by the size of the group. For rotations the group size is n; for the full dihedral group it is 2n.

The result is always an integer, which is a useful check on the arithmetic. Small cases such as a square with two colours can be checked by drawing the orbits.

Burnside's lemma is the bridge between group actions and ordinary counting problems.

## Theorem (Burnside's lemma counts orbits)

Let a finite group $G$ act on a finite set $X$. Then the number of orbits is
$$|X/G|=\frac{1}{|G|}\sum_{g\in G}|\mathrm{Fix}(g)|,$$
where $\mathrm{Fix}(g)=\{x\in X: gx=x\}$.

## Proof

Count the set $S=\{(g,x): gx=x\}$ in two ways. Summing over $g$ gives $\sum_g|\mathrm{Fix}(g)|$. Summing over $x$ gives $\sum_x|\mathrm{Stab}(x)|$, and by orbit–stabiliser each $x$ in an orbit $O$ contributes $|G|/|O|$, so the orbit $O$ contributes $|G|$ in total. Hence $\sum_g|\mathrm{Fix}(g)|=|G|\cdot|X/G|$, and dividing by $|G|$ gives the claim.

## Worked example

Count the necklaces of length $4$ over two colours, up to rotation. There are $2^4=16$ strings, and $G=C_4$ acts by cyclic shifts.

**Step 1.** The identity fixes all $16$ strings.

**Step 2.** A shift by one position fixes only the constant strings, $0000$ and $1111$: $2$ strings.

**Step 3.** A shift by two positions fixes strings of the form $abab$: $2^2=4$ strings.

**Step 4.** A shift by three positions fixes the same two constant strings.

**Answer.** $\frac14(16+2+4+2)=6$ necklaces.

**Check.** Listing them gives $0000$, $0001$, $0011$, $0101$, $0111$, $1111$, exactly six, and $0101$ is the one that is not a rotation of any of the others because its period is 2.

### Common mistake

Dividing $|X|$ by $|G|$ assumes every orbit has size $|G|$, which fails exactly when an object has symmetry. The constant strings have orbit size 1 and that is why the average of fixed-point counts is needed.
