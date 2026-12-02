# Writhe of a diagram

The writhe is the signed count of crossings in an oriented diagram. It is not a knot invariant, because a Reidemeister move can change it, but it corrects the bracket to a polynomial invariant.

## Signed count

A positive crossing contributes plus one and a negative crossing minus one. The writhe is the sum over all crossings.

## The trefoil

The standard positive trefoil diagram has three positive crossings. Its writhe is three.

## The range

A diagram with \(n\) crossings has writhe between \(-n\) and \(n\) in steps of two. The number of possible values is \(n + 1\).

To check your understanding, add the signs, count the positive crossings and count the possible values.

Writhe records the signs of the crossings.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For a knot diagram $D$, the writhe $w(D) = \sum_{c} \varepsilon(c)$ is unchanged by
Reidemeister moves II and III and changes by $\pm 1$ under a Reidemeister I move. Hence $w$ is not a
knot invariant. For a two-component diagram, the linking number
$\operatorname{lk} = \tfrac12\sum_{\text{mixed } c}\varepsilon(c)$ is invariant under all three
moves.

## Proof

*RII.* The move introduces two crossings between the two arcs involved. Walking the arcs shows one
crossing is positive and the other negative, so the two signs cancel and $\Delta w = 0$.

*RIII.* The triangle move slides one strand across a crossing of two others; the three crossings keep
their over-under pattern up to relabelling, so the multiset of signs, hence the sum, is unchanged.

*RI.* A kink introduces one crossing of a single sign, so $w$ changes by $\pm 1$ while the knot type
does not change.

*Linking number.* The same cancellation applies to the mixed crossings, and mixed crossings are
exactly those counted in $\operatorname{lk}$. $\blacksquare$

## Worked example

Compute writhes and a linking number.

**Step 1.** In the standard trefoil diagram all three crossings have the same sign, so
$w = 3$ (or $-3$ for the mirror, depending on orientation conventions).

**Step 2.** In the standard figure-eight diagram the signs are two positive and two negative, so
$w = 0$.

**Step 3.** For the Hopf link, the two crossings are both mixed, both positive, so
$\operatorname{lk} = \tfrac12(1 + 1) = 1$.

**Step 4.** Reverse one component of the Hopf link: both signs flip and $\operatorname{lk} = -1$.

**Answer.** $w(\text{trefoil}) = 3$, $w(\text{figure-eight}) = 0$, and the Hopf link has linking
number $\pm 1$ according to orientation.

**Check.** The linking number is symmetric in the two components because the sum counts the same
crossings either way, and reversing one orientation negates it, consistent with the geometric
meaning of signed intersections.

### Counterexample

The writhe of a diagram is not an invariant of the knot. Add one kink to a trefoil diagram: the knot
is still the trefoil, but the writhe has changed from $3$ to $4$ (for a positive kink). This is
precisely why the Kauffman bracket must be normalised by $(-A^3)^{-w}$ to produce an invariant.
