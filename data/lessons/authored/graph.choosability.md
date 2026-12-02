# Choosability

Choosability asks for the smallest list size that guarantees a choice of distinct colours from arbitrary lists.

## The definition

A graph is \(k\)-choosable when every assignment of lists of size \(k\) admits a proper colouring that picks one colour from each list. The choosability \(\mathrm{ch}(G)\) is the least such \(k\).

## Relation to chromatic number

Every graph satisfies \(\chi(G)\le\mathrm{ch}(G)\), because a common list of size \(\chi(G)\) reduces to ordinary colouring. Equality can fail, and the smallest failures are complete bipartite graphs.

## Basic values

A path is 2-choosable, an even cycle is 2-choosable and an odd cycle is 3-choosable. The complete graph \(K_n\) has choosability \(n\), since all lists can be identical.

To check your understanding, assign a list to each vertex, use identical lists and colour a path from lists.

Lists are harder than a shared palette, and the gap between the two numbers is real.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (list chromatic number exceeds the chromatic number in general)

Assign to each vertex $v$ a list $L(v)$ of available colours. A graph is $k$-choosable if every assignment of lists of size $k$ admits a proper colouring with each vertex taking a colour from its own list. The list chromatic number $\chi_\ell(G)$ is the least such $k$, and $\chi(G)\le\chi_\ell(G)$.

## Proof

Give every vertex the same list of $k$ colours: a proper colouring from those lists is exactly a proper $k$-colouring, so $\chi_\ell(G)\ge\chi(G)$. The inequality can be strict, and it is an equality for forests: a leaf whose neighbour is already coloured has at most one forbidden colour, so with two colours available it always has a free one, and removing leaves inwards colours the whole forest.

## Worked example

Test the path $P_4$ with lists $L_1=\{1,2\}$, $L_2=\{1,3\}$, $L_3=\{2,3\}$, $L_4=\{1,2\}$.

**Step 1.** Colour vertex 1 with 1.

**Step 2.** Vertex 2 avoids 1, so take 3.

**Step 3.** Vertex 3 avoids 3, so take 2.

**Step 4.** Vertex 4 avoids 2, so take 1.

**Answer.** The colouring $1,3,2,1$ is proper and respects every list, so $P_4$ is 2-choosable.

**Check.** Each list contains two colours and each vertex avoided exactly one colour, which is why the greedy pass never got stuck.

### Common mistake

Assuming $\chi_\ell=\chi$ for every graph and therefore testing choosability by the chromatic number alone.
