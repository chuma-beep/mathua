# The Hadwiger number

The Hadwiger number is the order of the largest complete graph that appears as a minor.

## The definition

The Hadwiger number \(h(G)\) is the largest \(t\) such that \(K_t\) is a minor of \(G\). Contracting edges and deleting vertices and edges produces the minor.

## Relation to colouring

Hadwiger's conjecture states that \(\chi(G)\le h(G)\). The conjecture holds for \(t\le 6\), and it would imply the four colour theorem at \(t=5\).

## Values

The complete graph \(K_n\) has \(h=n\). A path has \(h=2\), and a cycle has \(h=3\) because contracting a path leaves a triangle. A tree with at least one edge also has \(h=2\).

To check your understanding, contract an edge, state the conjecture and compute a complete graph.

Minors can only make a graph denser, and the largest complete minor measures how dense it is.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Hadwiger number and clique minors)

The Hadwiger number $\\mathrm{had}(G)$ is the largest $k$ with $K_k$ a minor of $G$. Then $\\mathrm{had}(G)\\ge\\chi(G)$ is Hadwigers conjecture, proved for $k\\le6$; $\\mathrm{had}(K_n)=n$, and for planar graphs $\\mathrm{had}\\le4$, with equality for $K_4$.

## Proof

A proper $k$-colouring with $k=\\chi$ can be refined greedily, but the direct implication is the conjecture for general graphs; it is a theorem for $k\\le6$ by Robertson, Seymour and Thomas. For complete graphs every $K_k$ with $k\\le n$ is a subgraph, hence a minor, so the number is $n$. Planarity forbids $K_5$ as a minor, so $\\mathrm{had}\\le4$, and $K_4$ attains it.

## Worked example

**Step 1.** $\\chi(C_5)=3$ and $C_5$ has no $K_4$ minor because a $4$-vertex minor needs at least four branch sets.
**Step 2.** Contracting two edges of $C_5$ gives a triangle, so $K_3$ is a minor.
**Step 3.** Hence $\\mathrm{had}(C_5)=3=\\chi(C_5)$ and Hadwigers bound holds with equality.

**Answer.** $\\mathrm{had}(C_5)=3$; $\\mathrm{had}(K_n)=n$; $\\mathrm{had}\\le4$ for planar graphs.

**Check.** A $K_4$ minor of $C_5$ would need four disjoint connected branch sets covering five vertices, hence one branch set of size two and three singletons; the two-vertex set has at most two neighbours, so the three remaining branch sets cannot be pairwise adjacent.

### Common mistake

Reading the Hadwiger number as the clique number: $C_5$ has clique number $2$ but Hadwiger number $3$.
