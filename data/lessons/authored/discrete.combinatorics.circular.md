# Circular arrangements

## Why rotations are the same

Arranging \(n\) people around a round table counts fewer orders than arranging them in a row, because a rotation of the whole table is not a new seating. The row has \(n!\) orders, and each seating at the table is written by exactly \(n\) of them, one for each person who could be counted as first.

## The (n-1)! rule

Dividing the \(n!\) row orders by the \(n\) rotations gives

\[(n-1)!\]

seatings around the table. Four people sit in \(3! = 6\) distinct ways, not \(4! = 24\).

The same count answers a different question about a loop: the number of distinct necklaces on \(n\) beads, all different, is \((n-1)!\), because a necklace is a circle of beads and turning the necklace is not a change.

## Reversals and reflections

If a seating and its mirror image are also the same, divide by 2 as well, which is allowed only when \(n \ge 3\), because with two people the mirror of a seating is a rotation of it and dividing by 2 would count the single seating as a half.

Six people can be seated around a table in \(5! = 120\) ways, and in \(120/2 = 60\) ways once reflections are counted as the same seating.

## Theorem (circular arrangements)

The number of ways to seat $n$ distinct people around a round table, with rotations considered the same, is $(n-1)!$. If reflections are also identified, the count is $(n-1)!/2$ for $n\ge3$.

## Proof

Fix one person, say the host, and read the others clockwise from the host's seat. Each circular arrangement corresponds to exactly one ordering of the remaining $n-1$ people, and every ordering produces a distinct arrangement, so the count is $(n-1)!$. For reflections, the reversal map has no fixed point when $n\ge3$ (reversing a cyclic order cannot preserve it unless every person is opposite a mirror, which forces at most two distinct people), so the reflection group of order 2 acts freely and halves the count.

## Worked example

Seat five people $A,B,C,D,E$ around a table.

**Step 1.** Fix $A$ at a reference seat: $4!=24$ clockwise orders of the others.

**Step 2.** Check one arrangement, $A,B,C,D,E$ clockwise. Its rotations are the same seating, so they are not counted again.

**Step 3.** If the table has a mirror symmetry (a bracelet), $A,B,C,D,E$ and $A,E,D,C,B$ are identified.

**Answer.** $24$ seatings up to rotation, and $12$ up to rotation and reflection.

**Check.** With $n=3$ the formula gives $(3-1)!=2$ up to rotation and $1$ up to reflection, which matches the two cyclic orders $ABC$ and $ACB$ being one class once mirror images are merged.

### Common mistake

Using $n!$ counts every rotation separately: the five rotations of one seating are five of the $120$ arrangements. A second error is applying the halving to $n=2$, where the reversal is the identity map and the count stays $(2-1)!=1$.
