# Conjugacy classes

Two elements are conjugate when some inner automorphism carries one to the other. Conjugacy classes partition a group and index its irreducible characters.

## Counting classes

For the symmetric group \(S_n\), conjugacy classes correspond to partitions of \(n\), because a permutation is determined up to conjugacy by its cycle type.

## Dihedral classes

In \(D_n\), rotations fall into classes according to the rotation angle, and reflections split into one or two classes according to the parity of \(n\).

## Abelian case

In an abelian group every conjugacy class is a singleton, so the number of classes equals the order of the group.

To check your understanding, count partitions, separate rotations and identify singletons.

Conjugacy is an equivalence relation, and its classes are the orbits of the conjugation action.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Conjugacy classes partition the group)

Conjugacy, $a \sim b$ iff $b = gag^{-1}$ for some $g$, is an equivalence relation whose classes partition $G$. The class of $a$ has size $[G : C_G(a)]$, where $C_G(a)$ is the centraliser.

## Proof

Reflexivity uses $g = e$, symmetry uses $g^{-1}$, and transitivity multiplies conjugating elements. The orbit-stabiliser theorem applied to the action of $G$ on itself by conjugation gives $|{\rm Cl}(a)| = |G|/|C_G(a)|$, since the stabiliser of $a$ is precisely the centraliser.

## Worked example

Find the conjugacy classes of $S_3$.

**Step 1.** Conjugation preserves cycle type.

**Step 2.** Cycle types: $1^3$, $2^1 1^1$, $3^1$, with sizes $1, 3, 2$.

**Step 3.** The class sizes sum to $6 = |S_3|$.

**Answer.** The classes are $\{e\}$, $\{(12),(13),(23)\}$ and $\{(123),(132)\}$.

**Check.** The centraliser of a transposition is $\{e, (12)\}$ of order $2$, giving class size $6/2 = 3$, matching the middle class.

### Counterexample

Conjugacy classes need not be closed under multiplication, and their sizes need not divide the group order in a naive way. In $S_3$ the product of two transpositions $(12)(13) = (132)$ lies in the class of 3-cycles, so a product of class elements leaves the class. A union of classes is a normal subgroup only when the union is itself closed, which is why normality is a real condition rather than a bookkeeping one.
