# Acyclic coloring

An acyclic colouring is proper and every two colour classes induce a forest.

## The definition

A proper colouring is acyclic when the union of any two colour classes is a forest. Equivalently, no cycle uses only two colours.

## The bound

Every graph of maximum degree \(\Delta\) has an acyclic colouring with \(O(\Delta^{4/3})\) colours, and the current best bounds are close to that order. Trees and complete graphs sit at the two extremes.

## Basic values

A tree has acyclic chromatic number two, because two colours already give a forest. The complete graph \(K_n\) needs \(n\) colours, since any two classes meet in at most one edge. A cycle \(C_n\) needs three colours.

To check your understanding, colour properly, state the degree bound and colour a tree.

Forbidding bichromatic cycles is much stronger than forbidding monochromatic edges.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (acyclic colouring)

An acyclic colouring is a proper colouring in which no cycle is 2-coloured. The acyclic chromatic number $\chi_a(G)$ satisfies $\chi_a(G)\ge\chi(G)$, with $\chi_a(G)=2$ exactly for forests and $\chi_a(C_5)=3$.

## Proof

A proper colouring that uses only two colours on a cycle makes that cycle 2-coloured, so an acyclic colouring with two colours cannot contain a cycle; conversely a forest with two colours has no cycle at all, so the two-colour condition is vacuous and $\chi_a=2$. The general inequality holds because an acyclic colouring is in particular proper.

## Worked example

Show that $C_5$ needs three colours acyclically.

**Step 1.** With two colours on an odd cycle, the colouring cannot alternate, so some two adjacent vertices share a colour, which is already improper.

**Step 2.** Three colours suffice: colour the vertices $1,2,1,2,3$ around the cycle.

**Step 3.** The only cycle is the whole $C_5$, which uses all three colours and is therefore not 2-coloured.

**Answer.** $\chi_a(C_5)=3$, the same as $\chi(C_5)$ but for the stronger reason.

**Check.** No cycle is 2-coloured since there is only one cycle and it uses three colours; the properness is checked on each of the five edges.

### Common mistake

Believing acyclic colouring only forbids monochromatic cycles, which a proper colouring already excludes.
