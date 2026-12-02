# Knot Theory Basics

**Knot:** An embedding of $S^1$ in $\mathbb{R}^3$ (or $S^3$). The unknot bounds a disc; the trefoil with 3 crossings is the simplest nontrivial knot; the knot group $\pi_1$ of the complement is a knot invariant.

## Worked: the trefoil is knotted

Show the trefoil $T$ is not the unknot:

1. Count crossings in the standard diagram: 3, minimal over all diagrams of $T$.
2. The unknot has a diagram with 0 crossings, and crossing number is a knot invariant.
3. Since 3 differs from 0, $T$ cannot be deformed into the unknot.

So crossing number already separates the trefoil from the unknot: the simplest invariant does real work.

## Worked: the knot group

Compute the invariant for the unknot versus the trefoil:

1. The unknot complement deformation-retracts to a solid torus, so its group is $\mathbb{Z}$.
2. The trefoil complement has group with presentation $\langle x,y\mid x^2=y^3\rangle$, nonabelian.
3. Nonabelian differs from $\mathbb{Z}$, confirming the trefoil is knotted independently of diagrams.

So the knot group sees knottedness algebraically: abelian $\mathbb{Z}$ for the unknot, nonabelian for the trefoil.

## Worked: polynomials distinguish

Tell the trefoil from the figure-eight knot:

1. The trefoil is $3_1$ (3 crossings); the figure-eight is $4_1$ (4 crossings).
2. Their Jones polynomials differ: the trefoil's is nontrivially asymmetric while the figure-eight's is symmetric.
3. Gordon-Luecke adds the capstone: the complement (hence its group) determines the knot completely.

So invariants stack up: crossing numbers, Jones polynomials, and finally the whole complement classify knots.

## Theorem

**Theorem.** Every knot has a diagram, every diagram can be put in the form of a polygon with finitely many crossings, and two diagrams represent the same knot if and only if they are related by a finite sequence of Reidemeister moves I, II and III together with planar isotopy.

## Proof

A knot is a tame embedding $S^1 \hookrightarrow S^3$, and tameness means it is ambient isotopic to a polygonal knot; projecting a polygonal knot onto a plane in general position gives a diagram with finitely many transverse double points and no triple points. This proves existence of diagrams.

For the move theorem, suppose two diagrams $D_0$ and $D_1$ represent the same knot, so there is an ambient isotopy $H_t$ carrying one embedding to the other. Subdivide the isotopy into small steps so that at each step only one crossing is created or destroyed, or one arc is slid past another. A generic planar isotopy can be decomposed into moves that change no crossing; a step that creates or destroys a crossing is Reidemeister I; a step in which two strands pass through each other is Reidemeister II; and a step in which a strand crosses a crossing is Reidemeister III. A compactness argument on $[0,1]$ gives a finite subdivision, so finitely many moves suffice.

## Worked example

Show that a Reidemeister I move does not change the knot type.

**Step 1.** Draw a diagram with a single curl, a loop with one crossing.

**Step 2.** Smooth the curl: the loop can be pulled straight through itself, which in the diagram removes the crossing without altering any of the other crossings.

**Step 3.** Read the sequence: the curl is a disc with a twisted band, and untwisting the band is an ambient isotopy supported in a small ball.

**Answer.** The two diagrams are related by one Reidemeister I move, so they represent the same knot, concretely the unknot in this example.

**Check.** Any knot invariant, such as the Jones polynomial after the writhe correction, is unchanged by the removal of the curl, which is the defining property the move theorem requires.

### Counterexample

Not every embedding $S^1 \to \mathbb{R}^3$ is a knot in the tame sense. The Fox-Artin arc is a wild embedding whose complement is not simply connected at infinity, and it has no diagram with finitely many crossings: any projection has infinitely many double points accumulating somewhere. So the move theorem, and every polynomial invariant defined through diagrams, fails for wild knots, and tameness is a genuine hypothesis.
