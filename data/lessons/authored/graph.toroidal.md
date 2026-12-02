# Toroidal graphs

Toroidal graphs embed on a surface with one handle, which admits the complete graph on seven vertices.

## The surface

The torus is orientable with genus one, so an embedding of a connected graph satisfies \(n-m+f=0\). A graph that embeds there is toroidal, and every planar graph is toroidal.

## Edge bound

A simple toroidal graph on \(n\ge 3\) vertices has at most \(3n\) edges. The bound comes from the Euler formula with every face of length at least three.

## Complete graphs

The complete graph \(K_7\) embeds on the torus and has \(21=3\cdot 7\) edges, so it meets the edge bound exactly. The complete graph \(K_8\) exceeds the bound and needs a surface of higher genus.

To check your understanding, set the Euler characteristic, bound the face lengths and count the edges of \(K_7\).

One handle raises the edge budget from \(3n-6\) to \(3n\), and \(K_7\) spends it completely.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (toroidal graphs are exactly the graphs of genus at most one)

A graph is toroidal when it embeds on the torus, that is when its orientable genus is $0$ or $1$. $K_7$, $K_{3,3}$ and the Petersen graph are toroidal, while $K_8$ is not.

## Proof

Genus is monotone under subgraphs and the torus has genus $1$, so any subgraph of a toroidal graph is toroidal and any graph with a toroidal subgraph containing a forbidden minor for the sphere need not be planar. For $K_8$, $n=8$, $m=28$ and the face bound gives $2-2g\\le8-28+56/3$, so $g\\ge(28-24+6)/2=5$; since $5>1$, $K_8$ is not toroidal.

## Worked example

**Step 1.** $K_7$ on the torus: $n=7$, $m=21$, $f=14$, and $7-21+14=0=2-2\\cdot1$.
**Step 2.** $K_8$: the edge bound gives $g\\ge(m-3n+6)/2=(28-24+6)/2=5$.
**Step 3.** Every embedding of $K_8$ therefore needs at least five handles.

**Answer.** $K_7$ is toroidal and $K_8$ is not.

**Check.** For $K_8$ the number $28-24+6=10$ is positive, and dividing by two gives the lower bound $5$ on the genus.

### Common mistake

Believing every nonplanar graph fits the torus, which fails from $K_8$ upwards.
