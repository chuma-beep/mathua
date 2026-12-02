# Defective coloring

Defective colouring allows a bounded number of same-colour neighbours instead of forbidding them.

## The definition

A \((k,d)\)-colouring uses \(k\) colours and gives every vertex at most \(d\) neighbours of its own colour. Ordinary colouring is the case \(d=0\).

## The degree bound

A graph of maximum degree \(\Delta\) always has a \((k,d)\)-colouring when \(k(d+1)\ge\Delta+1\). Greedily colouring in decreasing degree order keeps at most \(d\) same-colour neighbours.

## Edge counts

In a \((k,d)\)-colouring, each colour class induces a graph of maximum degree \(d\), so it has at most \(nd/2\) edges. Summing over classes bounds the total edges that can stay within colour classes.

To check your understanding, allow \(d\) same-colour neighbours, order by degree and bound one colour class.

Tolerating a few monochromatic edges buys a large reduction in the number of colours.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (defective colouring with bounded monochromatic degree)

A $(k,d)$-colouring partitions $V$ into $k$ classes each inducing maximum degree at most $d$. Every graph with maximum degree $\Delta$ has a $\left(\lceil(\Delta+1)/(d+1)\rceil,\,d\right)$-colouring.

## Proof

Greedily assign each vertex to a class in which it has at most $d$ neighbours, creating a new class if every existing class already has $d+1$ neighbours of the vertex. If $k$ classes existed and all rejected the vertex, it would have at least $k(d+1)$ neighbours; choosing $k=\lceil(\Delta+1)/(d+1)\rceil$ makes $k(d+1)\ge\Delta+1>\Delta$, a contradiction. Hence the greedy pass never needs more than $k$ classes.

## Worked example

Colour $C_5$ defectively with $k=2$ and $d=1$.

**Step 1.** $\Delta=2$, $d=1$, so the bound is $\lceil3/2\rceil=2$ classes.

**Step 2.** Colour the vertices $1,2,1,2,1$ around the cycle.

**Step 3.** Class 1 is $\{1,3,5\}$ inducing the single edge $5-1$, so its maximum degree is 1; class 2 is $\{2,4\}$ with no edge.

**Answer.** A $(2,1)$-colouring exists, so the defective chromatic number with defect 1 is at most 2 although $\chi(C_5)=3$.

**Check.** Each class induces at most one edge, so the maximum induced degree is 1 as required, and the bound $\lceil3/2\rceil=2$ is attained.

### Common mistake

Applying the ordinary chromatic number; allowing a bounded number of monochromatic edges is exactly what makes fewer classes possible.
