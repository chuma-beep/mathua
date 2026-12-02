# Crossing numbers

The crossing number is the minimum number of double points in any diagram of a knot. It is the simplest measure of how tangled a knot is.

## Torus knots

The torus knot \(T(p,q)\) has crossing number \(pq - \max(p,q)\). The trefoil is \(T(2,3)\), and \(6 - 3 = 3\).

## Small knots

The trefoil has crossing number three and the figure-eight knot has crossing number four. These are the two simplest nontrivial knots.

## Connected sums

Crossing numbers are subadditive under connected sum. The connected sum of two trefoils is a knot with crossing number six.

To check your understanding, multiply the parameters, recall the trefoil and add the crossing numbers.

The crossing number is the first invariant a diagram reveals.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Every knot diagram with at most two crossings represents the unknot.

## Proof

Take a diagram $D$ of a knot with $c \le 2$ crossings.

*Case $c = 0$.* A closed curve with no crossings is an embedded circle, so $D$ is the standard
unknot diagram.

*Case $c = 1$.* The single crossing joins the two arcs of the curve to itself; walking the curve
from the crossing, you return to the same crossing from the other side. That is exactly a
Reidemeister I kink, and a kink is removed by one Reidemeister I move. Hence $D$ reduces to a
crossing-free diagram.

*Case $c = 2$.* If either crossing is nugatory (a loop that bounds a disc avoiding the rest of the
diagram), remove it and fall back to $c = 1$. Otherwise both crossings are essential, so reading
the diagram as a closed braid on two strands it is $\sigma_1^{\pm 2}$, a full twist of two strands.
Full twists on two strands close to the unknot: pulling one strand over the other untwists the
diagram by two Reidemeister II moves.

In every case $D$ is an unknot diagram. $\blacksquare$

## Worked example

Show that the trefoil has crossing number exactly $3$.

**Step 1.** The standard alternating trefoil diagram has $3$ crossings, so $c(T) \le 3$.

**Step 2.** By the theorem no diagram with $0$, $1$ or $2$ crossings is knotted, so a knotted
diagram needs at least $3$.

**Step 3.** The trefoil is knotted: its Alexander polynomial is $t^2 - t + 1 \ne 1$, and the
Alexander polynomial of the unknot is $1$.

**Step 4.** Therefore the minimum is attained by the $3$-crossing diagram and not below it.

**Answer.** $c(\text{trefoil}) = 3$, and the standard diagram is minimal.

**Check.** The figure-eight knot needs $4$ crossings, and its reduced alternating diagram has
exactly $4$; a reduced alternating diagram always realises the crossing number, which is why
counting crossings in one good picture is enough for these two knots.

### Counterexample

The number of crossings *in a diagram* is not the crossing number. Draw the unknot as a circle
with two kinks: that diagram has $4$ crossings, yet $c(\text{unknot}) = 0$. A single picture gives
an upper bound; only a minimality argument, such as the theorem above, gives the exact value.
